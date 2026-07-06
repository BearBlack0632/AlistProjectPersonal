package handler

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"time"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"

	"github.com/gin-gonic/gin"
)

type AdminSurveyHandler struct{}

func NewAdminSurveyHandler() *AdminSurveyHandler {
	return &AdminSurveyHandler{}
}

type createSurveyRequest struct {
	Title          string `json:"title" binding:"required,max=200"`
	Description    string `json:"description"`
	StartAt        string `json:"start_at"`
	EndAt          string `json:"end_at"`
	MaxResponses   int    `json:"max_responses"`
	AllowAnonymous bool   `json:"allow_anonymous"`
}

type updateSurveyRequest struct {
	Title          string `json:"title"`
	Description    string `json:"description"`
	StartAt        string `json:"start_at"`
	EndAt          string `json:"end_at"`
	MaxResponses   int    `json:"max_responses"`
	AllowAnonymous *bool  `json:"allow_anonymous"`
}

// List returns paginated survey list
func (h *AdminSurveyHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	surveys, total := database.Store.Surveys.ListSurveys(page, pageSize)

	// Attach response counts
	type surveyItem struct {
		model.Survey
		ResponseCount int `json:"response_count"`
	}
	items := make([]surveyItem, 0, len(surveys))
	for _, sv := range surveys {
		responses := database.Store.SurveyResponses.FindBySurveyID(sv.ID)
		items = append(items, surveyItem{Survey: sv, ResponseCount: len(responses)})
	}

	middleware.RespondSuccess(c, gin.H{
		"surveys": items,
		"total":   total,
		"page":    page,
		"size":    pageSize,
	})
}

// Create creates a new survey
func (h *AdminSurveyHandler) Create(c *gin.Context) {
	var req createSurveyRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, _ := c.Get("user_id")

	sv := &model.Survey{
		Title:          req.Title,
		Description:    req.Description,
		Status:         model.SurveyDraft,
		MaxResponses:   req.MaxResponses,
		AllowAnonymous: req.AllowAnonymous,
		CreatedBy:      uint(userID.(uint)),
	}

	if req.StartAt != "" {
		if t, err := time.Parse(time.RFC3339, req.StartAt); err == nil {
			sv.StartAt = &t
		}
	}
	if req.EndAt != "" {
		if t, err := time.Parse(time.RFC3339, req.EndAt); err == nil {
			sv.EndAt = &t
		}
	}

	if err := database.Store.Surveys.CreateSurvey(sv); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to create survey")
		return
	}

	middleware.RespondCreated(c, sv)
}

// Get returns a survey with its questions
func (h *AdminSurveyHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid survey id")
		return
	}

	rec, ok := database.Store.Surveys.FindByID(uint(id))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "survey not found")
		return
	}
	sv := database.Store.Surveys.ToModel(rec)
	questions := database.Store.Questions.FindBySurveyID(sv.ID)

	middleware.RespondSuccess(c, gin.H{
		"survey":    sv,
		"questions": questions,
	})
}

// Update updates a survey
func (h *AdminSurveyHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid survey id")
		return
	}

	rec, ok := database.Store.Surveys.FindByID(uint(id))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "survey not found")
		return
	}
	sv := database.Store.Surveys.ToModel(rec)

	var req updateSurveyRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.Title != "" {
		sv.Title = req.Title
	}
	if req.Description != "" {
		sv.Description = req.Description
	}
	if req.StartAt != "" {
		if t, err := time.Parse(time.RFC3339, req.StartAt); err == nil {
			sv.StartAt = &t
		}
	}
	if req.EndAt != "" {
		if t, err := time.Parse(time.RFC3339, req.EndAt); err == nil {
			sv.EndAt = &t
		}
	}
	if req.MaxResponses > 0 {
		sv.MaxResponses = req.MaxResponses
	}
	if req.AllowAnonymous != nil {
		sv.AllowAnonymous = *req.AllowAnonymous
	}

	if err := database.Store.Surveys.UpdateSurvey(&sv); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to update survey")
		return
	}

	middleware.RespondSuccess(c, sv)
}

// Delete deletes a survey and all related data
func (h *AdminSurveyHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid survey id")
		return
	}

	surveyID := uint(id)

	// Delete all answers for this survey's questions
	questions := database.Store.Questions.FindBySurveyID(surveyID)
	for _, q := range questions {
		answers := database.Store.QuestionAnswers.FindByQuestionID(q.ID)
		for _, a := range answers {
			database.Store.QuestionAnswers.Delete(a.ID)
		}
		database.Store.Questions.Delete(q.ID)
	}

	// Delete all responses
	responses := database.Store.SurveyResponses.FindBySurveyID(surveyID)
	for _, r := range responses {
		database.Store.SurveyResponses.Delete(r.ID)
	}

	// Delete the survey
	if !database.Store.Surveys.Delete(surveyID) {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to delete survey")
		return
	}

	middleware.RespondSuccess(c, nil)
}

// Publish changes survey status to published
func (h *AdminSurveyHandler) Publish(c *gin.Context) {
	h.setStatus(c, model.SurveyPublished)
}

// Close changes survey status to closed
func (h *AdminSurveyHandler) Close(c *gin.Context) {
	h.setStatus(c, model.SurveyClosed)
}

func (h *AdminSurveyHandler) setStatus(c *gin.Context, status model.SurveyStatus) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid survey id")
		return
	}

	rec, ok := database.Store.Surveys.FindByID(uint(id))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "survey not found")
		return
	}
	sv := database.Store.Surveys.ToModel(rec)
	sv.Status = status

	if err := database.Store.Surveys.UpdateSurvey(&sv); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to update survey status")
		return
	}

	middleware.RespondSuccess(c, sv)
}

// GetStats returns statistics for a survey
func (h *AdminSurveyHandler) GetStats(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid survey id")
		return
	}

	surveyID := uint(id)
	rec, ok := database.Store.Surveys.FindByID(surveyID)
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "survey not found")
		return
	}
	sv := database.Store.Surveys.ToModel(rec)
	questions := database.Store.Questions.FindBySurveyID(surveyID)
	responses := database.Store.SurveyResponses.FindBySurveyID(surveyID)

	type questionStat struct {
		Question     model.Question       `json:"question"`
		TotalAnswers int                  `json:"total_answers"`
		AnswerCounts map[string]int       `json:"answer_counts"`
	}

	stats := make([]questionStat, 0, len(questions))
	for _, q := range questions {
		answers := database.Store.QuestionAnswers.FindByQuestionID(q.ID)
		counts := make(map[string]int)
		for _, a := range answers {
			key := a.AnswerText
			if key == "" {
				key = a.AnswerValue
			}
			counts[key]++
		}
		stats = append(stats, questionStat{
			Question:     q,
			TotalAnswers: len(answers),
			AnswerCounts: counts,
		})
	}

	middleware.RespondSuccess(c, gin.H{
		"survey":         sv,
		"total_responses": len(responses),
		"questions":      stats,
	})
}

// ExportStats exports survey statistics as CSV
func (h *AdminSurveyHandler) ExportStats(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid survey id")
		return
	}

	surveyID := uint(id)
	questions := database.Store.Questions.FindBySurveyID(surveyID)
	responses := database.Store.SurveyResponses.FindBySurveyID(surveyID)

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=survey_stats.csv")

	w := csv.NewWriter(c.Writer)
	defer w.Flush()

	// Header row (Chinese)
	header := []string{"回复ID", "用户ID", "提交时间"}
	for _, q := range questions {
		header = append(header, q.Title)
	}
	w.Write(header)

	// Data rows
	for _, resp := range responses {
		row := []string{
			strconv.FormatUint(uint64(resp.ID), 10),
			strconv.FormatUint(uint64(resp.UserID), 10),
			resp.SubmittedAt.Format("2006-01-02 15:04:05"),
		}
		answers := database.Store.QuestionAnswers.FindByResponseID(resp.ID)
		answerMap := make(map[uint]string)
		for _, a := range answers {
			answerMap[a.QuestionID] = a.AnswerText
			if a.AnswerText == "" {
				answerMap[a.QuestionID] = a.AnswerValue
			}
		}
		for _, q := range questions {
			row = append(row, answerMap[q.ID])
		}
		w.Write(row)
	}
}
