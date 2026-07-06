package handler

import (
	"net/http"
	"time"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"

	"github.com/gin-gonic/gin"
)

type FeedbackHandler struct{}

func NewFeedbackHandler() *FeedbackHandler {
	return &FeedbackHandler{}
}

type createFeedbackRequest struct {
	Category    model.FeedbackCategory `json:"category" binding:"required"`
	Title       string                 `json:"title" binding:"required"`
	Description string                 `json:"description" binding:"required"`
}

// Create submits a new feedback
func (h *FeedbackHandler) Create(c *gin.Context) {
	var req createFeedbackRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	uid := uint(userID.(uint))

	fb := &model.Feedback{
		UserID:      uid,
		Username:    username.(string),
		Category:    req.Category,
		Title:       req.Title,
		Description: req.Description,
		Status:      model.FeedbackOpen,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := database.Store.Feedbacks.CreateFeedback(fb); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to create feedback")
		return
	}

	middleware.RespondCreated(c, fb)
}

// MyFeedbacks returns the current user's feedbacks
func (h *FeedbackHandler) MyFeedbacks(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid := uint(userID.(uint))

	feedbacks := database.Store.Feedbacks.FindByUserID(uid)
	middleware.RespondSuccess(c, feedbacks)
}
