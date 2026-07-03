package handler

import (
	"net/http"
	"sync"
	"time"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"

	"github.com/gin-gonic/gin"
)

type AccessHandler struct {
	mu       sync.RWMutex
	unlocked map[uint]map[uint]time.Time
}

func NewAccessHandler() *AccessHandler {
	return &AccessHandler{unlocked: make(map[uint]map[uint]time.Time)}
}

type unlockRequest struct {
	Code string `json:"code" binding:"required"`
}

func (h *AccessHandler) Unlock(c *gin.Context) {
	var req unlockRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "access code is required")
		return
	}

	code, err := database.Store.AccessCodes.FindByCode(req.Code)
	if err != nil {
		middleware.RespondError(c, http.StatusNotFound, "invalid access code")
		return
	}
	if !code.IsActive {
		middleware.RespondError(c, http.StatusForbidden, "access code is no longer active")
		return
	}
	if code.ExpiresAt != nil && code.ExpiresAt.Before(time.Now()) {
		middleware.RespondError(c, http.StatusForbidden, "access code has expired")
		return
	}
	if code.MaxUses > 0 && code.UsedCount >= code.MaxUses {
		middleware.RespondError(c, http.StatusForbidden, "access code has reached maximum usage")
		return
	}

	code.UsedCount++
	database.Store.AccessCodes.UpdateAccessCode(code)

	if uid, exists := c.Get("user_id"); exists {
		userID := uid.(uint)

		// Update in-memory cache
		h.mu.Lock()
		if h.unlocked[userID] == nil {
			h.unlocked[userID] = make(map[uint]time.Time)
		}
		h.unlocked[userID][code.FolderID] = time.Now()
		h.mu.Unlock()

		// Persist user <-> access_code binding
		if _, err := database.Store.UserAccessCodes.FindByUserAndCode(userID, code.ID); err != nil {
			uac := &model.UserAccessCode{
				UserID:       userID,
				AccessCodeID: code.ID,
				FolderID:     code.FolderID,
			}
			database.Store.UserAccessCodes.Create(uac)
		}

		// Persist permission to database so user keeps access after re-entry
		if _, err := database.Store.Permissions.FindByUserAndFolder(userID, code.FolderID); err != nil {
			perm := &model.UserFolderPermission{
				UserID:     userID,
				FolderID:   code.FolderID,
				Permission: model.PermRead,
				GrantedBy:  code.CreatedBy,
			}
			database.Store.Permissions.CreatePermission(perm)
		}
	}

	// Return folder info
	folderRec, ok := database.Store.Folders.FindByID(code.FolderID)
	if ok {
		folder := database.Store.Folders.ToModel(folderRec)
		middleware.RespondSuccess(c, gin.H{"folder": folder})
	} else {
		middleware.RespondSuccess(c, gin.H{"folder_id": code.FolderID})
	}
}

func (h *AccessHandler) IsFolderUnlocked(userID, folderID uint) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.unlocked[userID] == nil {
		return false
	}
	t, ok := h.unlocked[userID][folderID]
	if !ok {
		return false
	}
	return time.Since(t) < 24*time.Hour
}

// ClearUserFolderUnlock removes the in-memory unlock entry for a user+folder
func (h *AccessHandler) ClearUserFolderUnlock(userID, folderID uint) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.unlocked[userID] != nil {
		delete(h.unlocked[userID], folderID)
	}
}
