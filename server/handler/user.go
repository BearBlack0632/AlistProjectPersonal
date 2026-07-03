package handler

import (
	"net/http"
	"strconv"

	"alist-gateway/database"
	"alist-gateway/middleware"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct{}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

type updateProfileRequest struct {
	Email string `json:"email"`
}

type changePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=128"`
}

// UpdateProfile updates the current user's profile
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid := userID.(uint)

	rec, ok := database.Store.Users.FindByID(uid)
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "user not found")
		return
	}
	user := database.Store.Users.ToModel(rec)

	var req updateProfileRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.Email != "" {
		user.Email = req.Email
	}

	if err := database.Store.Users.UpdateUser(&user); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to update profile")
		return
	}

	middleware.RespondSuccess(c, user.SafeUser())
}

// ChangePassword changes the current user's password
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid := userID.(uint)

	rec, ok := database.Store.Users.FindByID(uid)
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "user not found")
		return
	}
	user := database.Store.Users.ToModel(rec)

	var req changePasswordRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "old password is incorrect")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to hash password")
		return
	}

	user.PasswordHash = string(hash)
	if err := database.Store.Users.UpdateUser(&user); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to change password")
		return
	}

	middleware.RespondSuccess(c, nil)
}

// MyLogs returns the current user's access logs
func (h *UserHandler) MyLogs(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid := userID.(uint)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	logs, total := database.Store.AccessLogs.FindByUserID(uid, page, pageSize)

	middleware.RespondSuccess(c, gin.H{
		"logs":  logs,
		"total": total,
	})
}
