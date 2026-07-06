package handler

import (
	"net/http"
	"strconv"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"

	"github.com/gin-gonic/gin"
)

type AdminQuestionHandler struct{}

func NewAdminQuestionHandler() *AdminQuestionHandler {
	return &AdminQuestionHandler{}
}

type createQuestionRequest struct {
	SurveyID     uint   `json:"survey_id" binding:"required"`
	QuestionType string `json:"question_type" binding:"required,oneof=single_choice multi_choice text rating date"`
	Title        string `json:"title" binding:"required,max=500"`
	Description  string `json:"description"`
	Options      string `json:"options"` // JSON array string
	Required     bool   `json:"required"`
	SortOrder    int    `json:"sort_order"`
}

type updateQuestionRequest struct {
	QuestionType string `json:"question_type"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Options      string `json:"options"`
	Required     *bool  `json:"required"`
	SortOrder    *int   `json:"sort_order"`
}

type batchCreateRequest struct {
	SurveyID   uint                    `json:"survey_id" binding:"required"`
	Questions  []createQuestionRequest `json:"questions" binding:"required,min=1"`
}

type reorderRequest struct {
	Order []uint `json:"order" binding:"required"` // question IDs in desired order
}

// BatchCreate creates multiple questions at once
func (h *AdminQuestionHandler) BatchCreate(c *gin.Context) {
	var req batchCreateRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Verify survey exists
	if _, ok := database.Store.Surveys.FindByID(req.SurveyID); !ok {
		middleware.RespondError(c, http.StatusNotFound, "survey not found")
		return
	}

	var created []model.Question
	for i, qReq := range req.Questions {
		q := &model.Question{
			SurveyID:     req.SurveyID,
			QuestionType: model.QuestionType(qReq.QuestionType),
			Title:        qReq.Title,
			Description:  qReq.Description,
			Options:      qReq.Options,
			Required:     qReq.Required,
			SortOrder:    qReq.SortOrder,
		}
		if q.SortOrder == 0 {
			q.SortOrder = i + 1
		}
		if err := database.Store.Questions.CreateQuestion(q); err != nil {
			middleware.RespondError(c, http.StatusInternalServerError, "failed to create question")
			return
		}
		created = append(created, *q)
	}

	middleware.RespondCreated(c, created)
}

// Update updates a question
func (h *AdminQuestionHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid question id")
		return
	}

	rec, ok := database.Store.Questions.FindByID(uint(id))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "question not found")
		return
	}
	q := database.Store.Questions.ToModel(rec)

	var req updateQuestionRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.QuestionType != "" {
		q.QuestionType = model.QuestionType(req.QuestionType)
	}
	if req.Title != "" {
		q.Title = req.Title
	}
	if req.Description != "" {
		q.Description = req.Description
	}
	if req.Options != "" {
		q.Options = req.Options
	}
	if req.Required != nil {
		q.Required = *req.Required
	}
	if req.SortOrder != nil {
		q.SortOrder = *req.SortOrder
	}

	if err := database.Store.Questions.UpdateQuestion(&q); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to update question")
		return
	}

	middleware.RespondSuccess(c, q)
}

// Delete deletes a question and its answers
func (h *AdminQuestionHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid question id")
		return
	}

	questionID := uint(id)

	// Delete all answers for this question
	answers := database.Store.QuestionAnswers.FindByQuestionID(questionID)
	for _, a := range answers {
		database.Store.QuestionAnswers.Delete(a.ID)
	}

	if !database.Store.Questions.Delete(questionID) {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to delete question")
		return
	}

	middleware.RespondSuccess(c, nil)
}

// Reorder updates the sort order of questions
func (h *AdminQuestionHandler) Reorder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid survey id")
		return
	}

	surveyID := uint(id)
	var req reorderRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Verify survey exists
	if _, ok := database.Store.Surveys.FindByID(surveyID); !ok {
		middleware.RespondError(c, http.StatusNotFound, "survey not found")
		return
	}

	for i, qID := range req.Order {
		rec, ok := database.Store.Questions.FindByID(qID)
		if !ok {
			continue
		}
		q := database.Store.Questions.ToModel(rec)
		q.SortOrder = i + 1
		database.Store.Questions.UpdateQuestion(&q)
	}

	middleware.RespondSuccess(c, nil)
}
