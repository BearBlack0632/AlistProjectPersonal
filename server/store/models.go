package store

import (
	"alist-gateway/model"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DataStore holds all CSV stores.
type DataStore struct {
	Users           *UserStore
	Folders         *FolderStore
	AccessCodes     *AccessCodeStore
	Permissions     *PermissionStore
	AccessLogs      *AccessLogStore
	Visibilities    *VisibilityStore
	Settings        *SettingStore
	UserAccessCodes *UserAccessCodeStore
	Surveys         *SurveyStore
	Questions       *QuestionStore
	SurveyResponses *SurveyResponseStore
	QuestionAnswers *QuestionAnswerStore
	Feedbacks       *FeedbackStore
}

// InitDataStore creates and loads all stores from the given data directory.
func InitDataStore(dataDir string) (*DataStore, error) {
	ds := &DataStore{}

	ds.Users = &UserStore{CSVStore: NewCSVStore(filepath.Join(dataDir, "users.csv"),
		[]string{"id", "username", "email", "password_hash", "role", "status", "wx_openid", "wx_unionid", "created_at", "updated_at"})}

	ds.Folders = &FolderStore{CSVStore: NewCSVStore(filepath.Join(dataDir, "folders.csv"),
		[]string{"id", "name", "alist_path", "description", "is_public", "parent_id", "sort_order", "status", "created_at", "updated_at"})}

	ds.AccessCodes = &AccessCodeStore{CSVStore: NewCSVStore(filepath.Join(dataDir, "access_codes.csv"),
		[]string{"id", "code", "folder_id", "max_uses", "used_count", "expires_at", "is_active", "created_by", "created_at", "updated_at"})}

	ds.Permissions = &PermissionStore{CSVStore: NewCSVStore(filepath.Join(dataDir, "permissions.csv"),
		[]string{"id", "user_id", "folder_id", "permission", "granted_by", "created_at", "updated_at"})}

	ds.AccessLogs = &AccessLogStore{CSVStore: NewCSVStore(filepath.Join(dataDir, "access_logs.csv"),
		[]string{"id", "user_id", "folder_id", "action", "file_path", "ip_address", "user_agent", "status_code", "created_at"})}

	ds.Visibilities = &VisibilityStore{CSVStore: NewCSVStore(filepath.Join(dataDir, "folder_visibility.csv"),
		[]string{"id", "folder_id", "mode", "created_at", "updated_at"})}

	ds.Settings = &SettingStore{CSVStore: NewCSVStore(filepath.Join(dataDir, "settings.csv"),
		[]string{"id", "key", "value", "created_at", "updated_at"})}

	ds.UserAccessCodes = &UserAccessCodeStore{CSVStore: NewCSVStore(filepath.Join(dataDir, "user_access_codes.csv"),
		[]string{"id", "user_id", "access_code_id", "folder_id", "created_at"})}

	ds.Surveys = &SurveyStore{CSVStore: NewCSVStore(filepath.Join(dataDir, "surveys.csv"),
		[]string{"id", "title", "description", "status", "start_at", "end_at", "max_responses", "allow_anonymous", "created_by", "created_at", "updated_at"})}

	ds.Questions = &QuestionStore{CSVStore: NewCSVStore(filepath.Join(dataDir, "questions.csv"),
		[]string{"id", "survey_id", "question_type", "title", "description", "options", "required", "sort_order", "created_at", "updated_at"})}

	ds.SurveyResponses = &SurveyResponseStore{CSVStore: NewCSVStore(filepath.Join(dataDir, "survey_responses.csv"),
		[]string{"id", "survey_id", "user_id", "submitted_at", "created_at"})}

	ds.QuestionAnswers = &QuestionAnswerStore{CSVStore: NewCSVStore(filepath.Join(dataDir, "question_answers.csv"),
		[]string{"id", "response_id", "question_id", "answer_text", "answer_value", "created_at"})}

	ds.Feedbacks = &FeedbackStore{CSVStore: NewCSVStore(filepath.Join(dataDir, "feedbacks.csv"),
		[]string{"id", "user_id", "username", "category", "title", "description", "status", "admin_reply", "created_at", "updated_at"})}

	// Load all stores from disk
	if err := ds.Users.Load(); err != nil {
		return nil, err
	}
	if err := ds.Folders.Load(); err != nil {
		return nil, err
	}
	if err := ds.AccessCodes.Load(); err != nil {
		return nil, err
	}
	if err := ds.Permissions.Load(); err != nil {
		return nil, err
	}
	if err := ds.AccessLogs.Load(); err != nil {
		return nil, err
	}
	if err := ds.Visibilities.Load(); err != nil {
		return nil, err
	}
	if err := ds.Settings.Load(); err != nil {
		return nil, err
	}
	if err := ds.UserAccessCodes.Load(); err != nil {
		return nil, err
	}
	if err := ds.Surveys.Load(); err != nil {
		return nil, err
	}
	if err := ds.Questions.Load(); err != nil {
		return nil, err
	}
	if err := ds.SurveyResponses.Load(); err != nil {
		return nil, err
	}
	if err := ds.QuestionAnswers.Load(); err != nil {
		return nil, err
	}
	if err := ds.Feedbacks.Load(); err != nil {
		return nil, err
	}
	return ds, nil
}

// ===================== UserStore =====================

type UserStore struct{ *CSVStore }

func (s *UserStore) ToModel(m map[string]string) model.User {
	var u model.User
	MapToStruct(m, &u)
	return u
}

func (s *UserStore) FindByUsername(username string) (*model.User, error) {
	rec, ok := s.FindOneWhere("username", username)
	if !ok {
		return nil, ErrNotFound
	}
	u := s.ToModel(rec)
	return &u, nil
}

func (s *UserStore) FindByWxOpenID(openid string) (*model.User, error) {
	rec, ok := s.FindOneWhere("wx_openid", openid)
	if !ok {
		return nil, ErrNotFound
	}
	u := s.ToModel(rec)
	return &u, nil
}

func (s *UserStore) CreateUser(u *model.User) error {
	rec := StructToMap(u)
	created, err := s.Create(rec)
	if err != nil {
		return err
	}
	*u = s.ToModel(created)
	return nil
}

func (s *UserStore) UpdateUser(u *model.User) error {
	rec := StructToMap(*u)
	delete(rec, "id")
	_, ok := s.Update(u.ID, rec)
	if !ok {
		return ErrNotFound
	}
	return nil
}

func (s *UserStore) ListUsers(search, role, status string, page, pageSize int) ([]model.User, int) {
	all := s.List()
	var filtered []map[string]string
	for _, r := range all {
		if search != "" {
			if !strings.Contains(strings.ToLower(r["username"]), strings.ToLower(search)) &&
				!strings.Contains(strings.ToLower(r["email"]), strings.ToLower(search)) {
				continue
			}
		}
		if role != "" && r["role"] != role {
			continue
		}
		if status != "" && r["status"] != status {
			continue
		}
		filtered = append(filtered, r)
	}
	total := len(filtered)
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i]["created_at"] > filtered[j]["created_at"]
	})
	start := (page - 1) * pageSize
	if start >= len(filtered) {
		return nil, total
	}
	end := start + pageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	var users []model.User
	for _, r := range filtered[start:end] {
		users = append(users, s.ToModel(r))
	}
	return users, total
}

// ===================== FolderStore =====================

type FolderStore struct{ *CSVStore }

func (s *FolderStore) ToModel(m map[string]string) model.Folder {
	var f model.Folder
	MapToStruct(m, &f)
	return f
}

func (s *FolderStore) CreateFolder(f *model.Folder) error {
	rec := StructToMap(f)
	created, err := s.Create(rec)
	if err != nil {
		return err
	}
	*f = s.ToModel(created)
	return nil
}

func (s *FolderStore) UpdateFolder(f *model.Folder) error {
	rec := StructToMap(*f)
	delete(rec, "id")
	_, ok := s.Update(f.ID, rec)
	if !ok {
		return ErrNotFound
	}
	return nil
}

func (s *FolderStore) FindByPath(path string) (*model.Folder, error) {
	rec, ok := s.FindOneWhere("alist_path", path)
	if !ok {
		return nil, ErrNotFound
	}
	f := s.ToModel(rec)
	return &f, nil
}

func (s *FolderStore) ListFolders(search string, page, pageSize int) ([]model.Folder, int) {
	all := s.List()
	var filtered []map[string]string
	for _, r := range all {
		if search != "" {
			if !strings.Contains(strings.ToLower(r["name"]), strings.ToLower(search)) &&
				!strings.Contains(strings.ToLower(r["alist_path"]), strings.ToLower(search)) {
				continue
			}
		}
		filtered = append(filtered, r)
	}
	total := len(filtered)
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i]["created_at"] > filtered[j]["created_at"]
	})
	start := (page - 1) * pageSize
	if start >= len(filtered) {
		return nil, total
	}
	end := start + pageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	var folders []model.Folder
	for _, r := range filtered[start:end] {
		folders = append(folders, s.ToModel(r))
	}
	return folders, total
}

// ===================== AccessCodeStore =====================

type AccessCodeStore struct{ *CSVStore }

func (s *AccessCodeStore) ToModel(m map[string]string) model.AccessCode {
	var ac model.AccessCode
	MapToStruct(m, &ac)
	return ac
}

func (s *AccessCodeStore) CreateAccessCode(ac *model.AccessCode) error {
	rec := StructToMap(ac)
	created, err := s.Create(rec)
	if err != nil {
		return err
	}
	*ac = s.ToModel(created)
	return nil
}

func (s *AccessCodeStore) UpdateAccessCode(ac *model.AccessCode) error {
	rec := StructToMap(*ac)
	delete(rec, "id")
	_, ok := s.Update(ac.ID, rec)
	if !ok {
		return ErrNotFound
	}
	return nil
}

func (s *AccessCodeStore) FindByCode(code string) (*model.AccessCode, error) {
	rec, ok := s.FindOneWhere("code", code)
	if !ok {
		return nil, ErrNotFound
	}
	ac := s.ToModel(rec)
	return &ac, nil
}

func (s *AccessCodeStore) ListCodes(page, pageSize int) ([]model.AccessCode, int) {
	all := s.List()
	total := len(all)
	sort.Slice(all, func(i, j int) bool {
		return all[i]["created_at"] > all[j]["created_at"]
	})
	start := (page - 1) * pageSize
	if start >= len(all) {
		return nil, total
	}
	end := start + pageSize
	if end > len(all) {
		end = len(all)
	}
	var codes []model.AccessCode
	for _, r := range all[start:end] {
		codes = append(codes, s.ToModel(r))
	}
	return codes, total
}

// ===================== PermissionStore =====================

type PermissionStore struct{ *CSVStore }

func (s *PermissionStore) ToModel(m map[string]string) model.UserFolderPermission {
	var p model.UserFolderPermission
	MapToStruct(m, &p)
	return p
}

func (s *PermissionStore) CreatePermission(p *model.UserFolderPermission) error {
	rec := StructToMap(p)
	created, err := s.Create(rec)
	if err != nil {
		return err
	}
	*p = s.ToModel(created)
	return nil
}

func (s *PermissionStore) FindByUserID(userID uint) []model.UserFolderPermission {
	recs := s.FindWhere("user_id", strconv.FormatUint(uint64(userID), 10))
	var perms []model.UserFolderPermission
	for _, r := range recs {
		perms = append(perms, s.ToModel(r))
	}
	return perms
}

func (s *PermissionStore) FindByUserAndFolder(userID, folderID uint) (*model.UserFolderPermission, error) {
	uidStr := strconv.FormatUint(uint64(userID), 10)
	fidStr := strconv.FormatUint(uint64(folderID), 10)
	for _, r := range s.List() {
		if r["user_id"] == uidStr && r["folder_id"] == fidStr {
			p := s.ToModel(r)
			return &p, nil
		}
	}
	return nil, ErrNotFound
}

// ===================== AccessLogStore =====================

type AccessLogStore struct{ *CSVStore }

func (s *AccessLogStore) ToModel(m map[string]string) model.AccessLog {
	var l model.AccessLog
	MapToStruct(m, &l)
	return l
}

func (s *AccessLogStore) CreateLog(l *model.AccessLog) error {
	rec := StructToMap(l)
	created, err := s.Create(rec)
	if err != nil {
		return err
	}
	*l = s.ToModel(created)
	return nil
}

func (s *AccessLogStore) FindByUserID(userID uint, page, pageSize int) ([]model.AccessLog, int) {
	uidStr := strconv.FormatUint(uint64(userID), 10)
	all := s.FindWhere("user_id", uidStr)
	total := len(all)
	sort.Slice(all, func(i, j int) bool {
		return all[i]["created_at"] > all[j]["created_at"]
	})
	start := (page - 1) * pageSize
	if start >= len(all) {
		return nil, total
	}
	end := start + pageSize
	if end > len(all) {
		end = len(all)
	}
	var logs []model.AccessLog
	for _, r := range all[start:end] {
		logs = append(logs, s.ToModel(r))
	}
	return logs, total
}

// ===================== VisibilityStore =====================

type VisibilityStore struct{ *CSVStore }

func (s *VisibilityStore) ToModel(m map[string]string) model.FolderVisibility {
	var v model.FolderVisibility
	MapToStruct(m, &v)
	return v
}

func (s *VisibilityStore) FindByFolderID(folderID uint) (*model.FolderVisibility, error) {
	rec, ok := s.FindOneWhere("folder_id", strconv.FormatUint(uint64(folderID), 10))
	if !ok {
		return nil, ErrNotFound
	}
	v := s.ToModel(rec)
	return &v, nil
}

func (s *VisibilityStore) SetVisibility(fv *model.FolderVisibility) error {
	fidStr := strconv.FormatUint(uint64(fv.FolderID), 10)
	existing, ok := s.FindOneWhere("folder_id", fidStr)
	if ok {
		id, _ := strconv.ParseUint(existing["id"], 10, 64)
		rec := StructToMap(*fv)
		delete(rec, "id")
		s.Update(uint(id), rec)
		fv.ID = uint(id)
		return nil
	}
	rec := StructToMap(fv)
	created, err := s.Create(rec)
	if err != nil {
		return err
	}
	*fv = s.ToModel(created)
	return nil
}

// ===================== SettingStore =====================

type SettingStore struct{ *CSVStore }

func (s *SettingStore) ToModel(m map[string]string) model.Setting {
	var st model.Setting
	MapToStruct(m, &st)
	return st
}

func (s *SettingStore) GetByKey(key string) (*model.Setting, error) {
	rec, ok := s.FindOneWhere("key", key)
	if !ok {
		return nil, ErrNotFound
	}
	st := s.ToModel(rec)
	return &st, nil
}

func (s *SettingStore) SetByKey(key, value string) error {
	existing, ok := s.FindOneWhere("key", key)
	if ok {
		id, _ := strconv.ParseUint(existing["id"], 10, 64)
		s.Update(uint(id), map[string]string{"value": value})
		return nil
	}
	st := model.Setting{Key: key, Value: value}
	rec := StructToMap(st)
	_, err := s.Create(rec)
	return err
}

func (s *SettingStore) ListSettings() []model.Setting {
	all := s.List()
	sort.Slice(all, func(i, j int) bool {
		return all[i]["key"] < all[j]["key"]
	})
	var settings []model.Setting
	for _, r := range all {
		settings = append(settings, s.ToModel(r))
	}
	return settings
}

// ===================== UserAccessCodeStore =====================

type UserAccessCodeStore struct{ *CSVStore }

func (s *UserAccessCodeStore) ToModel(m map[string]string) model.UserAccessCode {
	var uac model.UserAccessCode
	MapToStruct(m, &uac)
	return uac
}

func (s *UserAccessCodeStore) Create(uac *model.UserAccessCode) error {
	rec := StructToMap(uac)
	created, err := s.CSVStore.Create(rec)
	if err != nil {
		return err
	}
	*uac = s.ToModel(created)
	return nil
}

func (s *UserAccessCodeStore) FindByUserID(userID uint) []model.UserAccessCode {
	recs := s.FindWhere("user_id", strconv.FormatUint(uint64(userID), 10))
	var out []model.UserAccessCode
	for _, r := range recs {
		out = append(out, s.ToModel(r))
	}
	return out
}

func (s *UserAccessCodeStore) FindByAccessCodeID(accessCodeID uint) []model.UserAccessCode {
	recs := s.FindWhere("access_code_id", strconv.FormatUint(uint64(accessCodeID), 10))
	var out []model.UserAccessCode
	for _, r := range recs {
		out = append(out, s.ToModel(r))
	}
	return out
}

func (s *UserAccessCodeStore) FindByUserAndCode(userID, accessCodeID uint) (*model.UserAccessCode, error) {
	uidStr := strconv.FormatUint(uint64(userID), 10)
	acidStr := strconv.FormatUint(uint64(accessCodeID), 10)
	for _, r := range s.List() {
		if r["user_id"] == uidStr && r["access_code_id"] == acidStr {
			uac := s.ToModel(r)
			return &uac, nil
		}
	}
	return nil, ErrNotFound
}

func (s *UserAccessCodeStore) FindByUserAndFolder(userID, folderID uint) []model.UserAccessCode {
	uidStr := strconv.FormatUint(uint64(userID), 10)
	fidStr := strconv.FormatUint(uint64(folderID), 10)
	var out []model.UserAccessCode
	for _, r := range s.List() {
		if r["user_id"] == uidStr && r["folder_id"] == fidStr {
			out = append(out, s.ToModel(r))
		}
	}
	return out
}

func (s *UserAccessCodeStore) DeleteByUserAndFolder(userID, folderID uint) int {
	uidStr := strconv.FormatUint(uint64(userID), 10)
	fidStr := strconv.FormatUint(uint64(folderID), 10)
	count := 0
	for _, r := range s.List() {
		if r["user_id"] == uidStr && r["folder_id"] == fidStr {
			if id, err := strconv.ParseUint(r["id"], 10, 64); err == nil {
				s.CSVStore.Delete(uint(id))
				count++
			}
		}
	}
	return count
}

// ===================== Errors =====================

var ErrNotFound = &NotFoundError{}

type NotFoundError struct{}

func (e *NotFoundError) Error() string { return "record not found" }

// ===================== SurveyStore =====================

type SurveyStore struct{ *CSVStore }

func (s *SurveyStore) ToModel(m map[string]string) model.Survey {
	var sv model.Survey
	MapToStruct(m, &sv)
	return sv
}

func (s *SurveyStore) CreateSurvey(sv *model.Survey) error {
	rec := StructToMap(sv)
	created, err := s.Create(rec)
	if err != nil {
		return err
	}
	*sv = s.ToModel(created)
	return nil
}

func (s *SurveyStore) UpdateSurvey(sv *model.Survey) error {
	rec := StructToMap(*sv)
	delete(rec, "id")
	_, ok := s.Update(sv.ID, rec)
	if !ok {
		return ErrNotFound
	}
	return nil
}

func (s *SurveyStore) ListSurveys(page, pageSize int) ([]model.Survey, int) {
	all := s.List()
	total := len(all)
	sort.Slice(all, func(i, j int) bool {
		return all[i]["created_at"] > all[j]["created_at"]
	})
	start := (page - 1) * pageSize
	if start >= len(all) {
		return nil, total
	}
	end := start + pageSize
	if end > len(all) {
		end = len(all)
	}
	var surveys []model.Survey
	for _, r := range all[start:end] {
		surveys = append(surveys, s.ToModel(r))
	}
	return surveys, total
}

// ===================== QuestionStore =====================

type QuestionStore struct{ *CSVStore }

func (s *QuestionStore) ToModel(m map[string]string) model.Question {
	var q model.Question
	MapToStruct(m, &q)
	return q
}

func (s *QuestionStore) CreateQuestion(q *model.Question) error {
	rec := StructToMap(q)
	created, err := s.Create(rec)
	if err != nil {
		return err
	}
	*q = s.ToModel(created)
	return nil
}

func (s *QuestionStore) UpdateQuestion(q *model.Question) error {
	rec := StructToMap(*q)
	delete(rec, "id")
	_, ok := s.Update(q.ID, rec)
	if !ok {
		return ErrNotFound
	}
	return nil
}

func (s *QuestionStore) FindBySurveyID(surveyID uint) []model.Question {
	recs := s.FindWhere("survey_id", strconv.FormatUint(uint64(surveyID), 10))
	var questions []model.Question
	for _, r := range recs {
		questions = append(questions, s.ToModel(r))
	}
	sort.Slice(questions, func(i, j int) bool {
		return questions[i].SortOrder < questions[j].SortOrder
	})
	return questions
}

// ===================== SurveyResponseStore =====================

type SurveyResponseStore struct{ *CSVStore }

func (s *SurveyResponseStore) ToModel(m map[string]string) model.SurveyResponse {
	var sr model.SurveyResponse
	MapToStruct(m, &sr)
	return sr
}

func (s *SurveyResponseStore) CreateResponse(sr *model.SurveyResponse) error {
	rec := StructToMap(sr)
	created, err := s.Create(rec)
	if err != nil {
		return err
	}
	*sr = s.ToModel(created)
	return nil
}

func (s *SurveyResponseStore) FindBySurveyID(surveyID uint) []model.SurveyResponse {
	recs := s.FindWhere("survey_id", strconv.FormatUint(uint64(surveyID), 10))
	var responses []model.SurveyResponse
	for _, r := range recs {
		responses = append(responses, s.ToModel(r))
	}
	return responses
}

func (s *SurveyResponseStore) FindByUserID(userID uint) []model.SurveyResponse {
	recs := s.FindWhere("user_id", strconv.FormatUint(uint64(userID), 10))
	var responses []model.SurveyResponse
	for _, r := range recs {
		responses = append(responses, s.ToModel(r))
	}
	return responses
}

func (s *SurveyResponseStore) FindByUserAndSurvey(userID, surveyID uint) (*model.SurveyResponse, error) {
	uidStr := strconv.FormatUint(uint64(userID), 10)
	sidStr := strconv.FormatUint(uint64(surveyID), 10)
	for _, r := range s.List() {
		if r["user_id"] == uidStr && r["survey_id"] == sidStr {
			sr := s.ToModel(r)
			return &sr, nil
		}
	}
	return nil, ErrNotFound
}

// ===================== QuestionAnswerStore =====================

type QuestionAnswerStore struct{ *CSVStore }

func (s *QuestionAnswerStore) ToModel(m map[string]string) model.QuestionAnswer {
	var qa model.QuestionAnswer
	MapToStruct(m, &qa)
	return qa
}

func (s *QuestionAnswerStore) CreateAnswer(qa *model.QuestionAnswer) error {
	rec := StructToMap(qa)
	created, err := s.Create(rec)
	if err != nil {
		return err
	}
	*qa = s.ToModel(created)
	return nil
}

func (s *QuestionAnswerStore) FindByResponseID(responseID uint) []model.QuestionAnswer {
	recs := s.FindWhere("response_id", strconv.FormatUint(uint64(responseID), 10))
	var answers []model.QuestionAnswer
	for _, r := range recs {
		answers = append(answers, s.ToModel(r))
	}
	return answers
}

func (s *QuestionAnswerStore) FindByQuestionID(questionID uint) []model.QuestionAnswer {
	recs := s.FindWhere("question_id", strconv.FormatUint(uint64(questionID), 10))
	var answers []model.QuestionAnswer
	for _, r := range recs {
		answers = append(answers, s.ToModel(r))
	}
	return answers
}

// ===================== FeedbackStore =====================

type FeedbackStore struct{ *CSVStore }

func (s *FeedbackStore) ToModel(m map[string]string) model.Feedback {
	var fb model.Feedback
	MapToStruct(m, &fb)
	return fb
}

func (s *FeedbackStore) CreateFeedback(fb *model.Feedback) error {
	rec := StructToMap(fb)
	created, err := s.Create(rec)
	if err != nil {
		return err
	}
	*fb = s.ToModel(created)
	return nil
}

func (s *FeedbackStore) UpdateFeedback(fb *model.Feedback) error {
	rec := StructToMap(*fb)
	delete(rec, "id")
	_, ok := s.Update(fb.ID, rec)
	if !ok {
		return ErrNotFound
	}
	return nil
}

func (s *FeedbackStore) ListFeedbacks(category, status string, page, pageSize int) ([]model.Feedback, int) {
	all := s.List()
	var filtered []map[string]string
	for _, r := range all {
		if category != "" && r["category"] != category {
			continue
		}
		if status != "" && r["status"] != status {
			continue
		}
		filtered = append(filtered, r)
	}
	total := len(filtered)
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i]["created_at"] > filtered[j]["created_at"]
	})
	start := (page - 1) * pageSize
	if start >= len(filtered) {
		return nil, total
	}
	end := start + pageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	var feedbacks []model.Feedback
	for _, r := range filtered[start:end] {
		feedbacks = append(feedbacks, s.ToModel(r))
	}
	return feedbacks, total
}

func (s *FeedbackStore) FindByUserID(userID uint) []model.Feedback {
	recs := s.FindWhere("user_id", strconv.FormatUint(uint64(userID), 10))
	var feedbacks []model.Feedback
	for _, r := range recs {
		feedbacks = append(feedbacks, s.ToModel(r))
	}
	sort.Slice(feedbacks, func(i, j int) bool {
		return feedbacks[i].CreatedAt.After(feedbacks[j].CreatedAt)
	})
	return feedbacks
}

// helpers
func parseUintPtr(s string) *uint {
	if s == "" {
		return nil
	}
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return nil
	}
	u := uint(n)
	return &u
}

func parseTimePtr(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil
	}
	return &t
}
