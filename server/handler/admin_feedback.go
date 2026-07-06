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

type AdminFeedbackHandler struct{}

func NewAdminFeedbackHandler() *AdminFeedbackHandler {
	return &AdminFeedbackHandler{}
}

// List returns all feedbacks with optional category/status filter
func (h *AdminFeedbackHandler) List(c *gin.Context) {
	category := c.Query("category")
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	feedbacks, total := database.Store.Feedbacks.ListFeedbacks(category, status, page, pageSize)
	middleware.RespondSuccess(c, gin.H{
		"items": feedbacks,
		"total": total,
	})
}

// Get returns a single feedback by ID
func (h *AdminFeedbackHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid feedback id")
		return
	}
	rec, ok := database.Store.Feedbacks.FindByID(uint(id))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "feedback not found")
		return
	}
	fb := database.Store.Feedbacks.ToModel(rec)
	middleware.RespondSuccess(c, fb)
}

type updateFeedbackRequest struct {
	Status     model.FeedbackStatus `json:"status"`
	AdminReply string               `json:"admin_reply"`
}

// Update updates feedback status and/or admin reply
func (h *AdminFeedbackHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid feedback id")
		return
	}

	rec, ok := database.Store.Feedbacks.FindByID(uint(id))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "feedback not found")
		return
	}
	fb := database.Store.Feedbacks.ToModel(rec)

	var req updateFeedbackRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.Status != "" {
		fb.Status = req.Status
	}
	if req.AdminReply != "" {
		fb.AdminReply = req.AdminReply
	}
	fb.UpdatedAt = time.Now()

	if err := database.Store.Feedbacks.UpdateFeedback(&fb); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to update feedback")
		return
	}

	middleware.RespondSuccess(c, fb)
}

// Delete deletes a feedback
func (h *AdminFeedbackHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid feedback id")
		return
	}
	if !database.Store.Feedbacks.Delete(uint(id)) {
		middleware.RespondError(c, http.StatusNotFound, "feedback not found")
		return
	}
	middleware.RespondSuccess(c, gin.H{"message": "feedback deleted"})
}
