package handler

import (
	"net/http"
	"strconv"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"
	"alist-gateway/pwenc"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	EncryptKey string // AES-256 hex key for password encryption
}

func NewUserHandler(encryptKey string) *UserHandler {
	return &UserHandler{EncryptKey: encryptKey}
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

	// Verify old password — support both bcrypt (legacy) and AES (new)
	if pwenc.IsBcryptHash(user.PasswordHash) {
		if err := pwenc.CompareBcrypt(user.PasswordHash, req.OldPassword); err != nil {
			middleware.RespondError(c, http.StatusBadRequest, "old password is incorrect")
			return
		}
	} else {
		decrypted, err := pwenc.Decrypt(user.PasswordHash, h.EncryptKey)
		if err != nil || decrypted != req.OldPassword {
			middleware.RespondError(c, http.StatusBadRequest, "old password is incorrect")
			return
		}
	}

	encrypted, err := pwenc.Encrypt(req.NewPassword, h.EncryptKey)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to encrypt password")
		return
	}

	user.PasswordHash = encrypted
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
	if logs == nil {
		logs = []model.AccessLog{}
	}

	middleware.RespondSuccess(c, gin.H{
		"logs":  logs,
		"total": total,
	})
}

// MyAccessCodes returns the current user's linked access codes with folder info
func (h *UserHandler) MyAccessCodes(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid := userID.(uint)

	uacs := database.Store.UserAccessCodes.FindByUserID(uid)

	type accessCodeItem struct {
		AccessCodeID uint   `json:"access_code_id"`
		FolderID     uint   `json:"folder_id"`
		FolderName   string `json:"folder_name"`
		CreatedAt    string `json:"created_at"`
	}

	items := make([]accessCodeItem, 0)
	seen := make(map[uint]bool) // deduplicate by access_code_id
	for _, uac := range uacs {
		if seen[uac.AccessCodeID] {
			continue
		}
		seen[uac.AccessCodeID] = true

		folderName := ""
		if rec, ok := database.Store.Folders.FindByID(uac.FolderID); ok {
			folder := database.Store.Folders.ToModel(rec)
			folderName = folder.Name
		}

		items = append(items, accessCodeItem{
			AccessCodeID: uac.AccessCodeID,
			FolderID:     uac.FolderID,
			FolderName:   folderName,
			CreatedAt:    uac.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	middleware.RespondSuccess(c, items)
}
