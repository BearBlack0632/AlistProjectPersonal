package handler

import (
	"net/http"
	"strconv"
	"time"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"

	"github.com/gin-gonic/gin"
)

type SurveyHandler struct{}

func NewSurveyHandler() *SurveyHandler {
	return &SurveyHandler{}
}

type submitAnswerRequest struct {
	QuestionID  uint   `json:"question_id" binding:"required"`
	AnswerText  string `json:"answer_text"`
	AnswerValue string `json:"answer_value"`
}

type submitSurveyRequest struct {
	SurveyID uint                  `json:"survey_id" binding:"required"`
	Answers  []submitAnswerRequest `json:"answers" binding:"required,min=1"`
}

// ListAvailable returns all published and non-expired surveys
func (h *SurveyHandler) ListAvailable(c *gin.Context) {
	allSurveys, _ := database.Store.Surveys.ListSurveys(1, 1000)
	now := time.Now()

	var available []model.Survey
	for _, sv := range allSurveys {
		if sv.Status != model.SurveyPublished {
			continue
		}
		if sv.StartAt != nil && sv.StartAt.After(now) {
			continue
		}
		if sv.EndAt != nil && sv.EndAt.Before(now) {
			continue
		}
		// Check max responses
		if sv.MaxResponses > 0 {
			responses := database.Store.SurveyResponses.FindBySurveyID(sv.ID)
			if len(responses) >= sv.MaxResponses {
				continue
			}
		}
		available = append(available, sv)
	}

	// Check if user has already submitted
	userID, hasAuth := c.Get("user_id")
	type surveyItem struct {
		model.Survey
		AlreadySubmitted bool `json:"already_submitted"`
		ResponseCount    int  `json:"response_count"`
	}

	items := make([]surveyItem, 0, len(available))
	for _, sv := range available {
		item := surveyItem{Survey: sv}
		responses := database.Store.SurveyResponses.FindBySurveyID(sv.ID)
		item.ResponseCount = len(responses)
		if hasAuth {
			if _, err := database.Store.SurveyResponses.FindByUserAndSurvey(uint(userID.(uint)), sv.ID); err == nil {
				item.AlreadySubmitted = true
			}
		}
		items = append(items, item)
	}

	middleware.RespondSuccess(c, items)
}

// GetDetail returns survey detail with questions
func (h *SurveyHandler) GetDetail(c *gin.Context) {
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

	if sv.Status != model.SurveyPublished {
		middleware.RespondError(c, http.StatusForbidden, "survey is not available")
		return
	}

	questions := database.Store.Questions.FindBySurveyID(surveyID)

	middleware.RespondSuccess(c, gin.H{
		"survey":    sv,
		"questions": questions,
	})
}

// Submit submits a survey response
func (h *SurveyHandler) Submit(c *gin.Context) {
	var req submitSurveyRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Verify survey exists and is published
	rec, ok := database.Store.Surveys.FindByID(req.SurveyID)
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "survey not found")
		return
	}
	sv := database.Store.Surveys.ToModel(rec)
	if sv.Status != model.SurveyPublished {
		middleware.RespondError(c, http.StatusForbidden, "survey is not available")
		return
	}

	now := time.Now()
	if sv.StartAt != nil && sv.StartAt.After(now) {
		middleware.RespondError(c, http.StatusForbidden, "survey has not started yet")
		return
	}
	if sv.EndAt != nil && sv.EndAt.Before(now) {
		middleware.RespondError(c, http.StatusForbidden, "survey has ended")
		return
	}

	// Check max responses
	if sv.MaxResponses > 0 {
		responses := database.Store.SurveyResponses.FindBySurveyID(sv.ID)
		if len(responses) >= sv.MaxResponses {
			middleware.RespondError(c, http.StatusForbidden, "survey has reached maximum responses")
			return
		}
	}

	userID, _ := c.Get("user_id")
	uid := uint(userID.(uint))

	// Check if user already submitted
	if _, err := database.Store.SurveyResponses.FindByUserAndSurvey(uid, sv.ID); err == nil {
		middleware.RespondError(c, http.StatusConflict, "you have already submitted a response")
		return
	}

	// Create response
	resp := &model.SurveyResponse{
		SurveyID:    sv.ID,
		UserID:      uid,
		SubmittedAt: now,
	}
	if err := database.Store.SurveyResponses.CreateResponse(resp); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to create response")
		return
	}

	// Create answers
	questions := database.Store.Questions.FindBySurveyID(sv.ID)
	questionMap := make(map[uint]model.Question)
	for _, q := range questions {
		questionMap[q.ID] = q
	}

	// Validate required questions
	answeredQIDs := make(map[uint]bool)
	for _, a := range req.Answers {
		answeredQIDs[a.QuestionID] = true
	}
	for _, q := range questions {
		if q.Required && !answeredQIDs[q.ID] {
			middleware.RespondError(c, http.StatusBadRequest, "question '"+q.Title+"' is required")
			return
		}
	}

	for _, aReq := range req.Answers {
		answer := &model.QuestionAnswer{
			ResponseID:  resp.ID,
			QuestionID:  aReq.QuestionID,
			AnswerText:  aReq.AnswerText,
			AnswerValue: aReq.AnswerValue,
		}
		if err := database.Store.QuestionAnswers.CreateAnswer(answer); err != nil {
			middleware.RespondError(c, http.StatusInternalServerError, "failed to create answer")
			return
		}
	}

	middleware.RespondCreated(c, resp)
}

// MyResponses returns the current user's survey responses
func (h *SurveyHandler) MyResponses(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid := uint(userID.(uint))

	responses := database.Store.SurveyResponses.FindByUserID(uid)

	type responseItem struct {
		model.SurveyResponse
		SurveyTitle string         `json:"survey_title"`
		SurveyStatus model.SurveyStatus `json:"survey_status"`
		Answers     []model.QuestionAnswer `json:"answers"`
	}

	items := make([]responseItem, 0, len(responses))
	for _, resp := range responses {
		item := responseItem{SurveyResponse: resp}
		if rec, ok := database.Store.Surveys.FindByID(resp.SurveyID); ok {
			sv := database.Store.Surveys.ToModel(rec)
			item.SurveyTitle = sv.Title
			item.SurveyStatus = sv.Status
		}
		item.Answers = database.Store.QuestionAnswers.FindByResponseID(resp.ID)
		items = append(items, item)
	}

	middleware.RespondSuccess(c, items)
}
