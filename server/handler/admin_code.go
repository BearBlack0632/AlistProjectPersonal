package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"

	"github.com/gin-gonic/gin"
)

type AdminCodeHandler struct{}

func NewAdminCodeHandler() *AdminCodeHandler { return &AdminCodeHandler{} }

type createCodeRequest struct {
	FolderID  uint   `json:"folder_id" binding:"required"`
	MaxUses   int    `json:"max_uses"`
	ExpiresAt string `json:"expires_at"`
}

type updateCodeRequest struct {
	MaxUses   int    `json:"max_uses"`
	ExpiresAt string `json:"expires_at"`
	IsActive  *bool  `json:"is_active"`
}

func parseOptionalTime(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil
	}
	return &t
}

func (h *AdminCodeHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	codes, total := database.Store.AccessCodes.ListCodes(page, pageSize)

	// Enrich each code with folder info
	type codeWithFolder struct {
		model.AccessCode
		Folder *model.Folder `json:"folder"`
	}
	result := make([]codeWithFolder, 0, len(codes))
	for _, code := range codes {
		item := codeWithFolder{AccessCode: code}
		if code.FolderID > 0 {
			if rec, ok := database.Store.Folders.FindByID(code.FolderID); ok {
				f := database.Store.Folders.ToModel(rec)
				item.Folder = &f
			}
		}
		result = append(result, item)
	}

	middleware.RespondSuccess(c, gin.H{"codes": result, "total": total, "page": page, "size": pageSize})
}

func (h *AdminCodeHandler) Create(c *gin.Context) {
	var req createCodeRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.FolderID == 0 {
		middleware.RespondError(c, http.StatusBadRequest, "folder_id is required")
		return
	}

	code := h.generateCode()
	ac := &model.AccessCode{
		Code: code, FolderID: req.FolderID, MaxUses: req.MaxUses,
		ExpiresAt: parseOptionalTime(req.ExpiresAt), IsActive: true,
	}
	if uid, ok := c.Get("user_id"); ok {
		ac.CreatedBy = uid.(uint)
	}

	if err := database.Store.AccessCodes.CreateAccessCode(ac); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to create code")
		return
	}
	middleware.RespondCreated(c, ac)
}

func (h *AdminCodeHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid code id")
		return
	}

	rec, ok := database.Store.AccessCodes.FindByID(uint(id))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "code not found")
		return
	}
	code := database.Store.AccessCodes.ToModel(rec)

	var req updateCodeRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.MaxUses > 0 {
		code.MaxUses = req.MaxUses
	}
	if req.ExpiresAt != "" {
		code.ExpiresAt = parseOptionalTime(req.ExpiresAt)
	}
	if req.IsActive != nil {
		code.IsActive = *req.IsActive
	}

	if err := database.Store.AccessCodes.UpdateAccessCode(&code); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to update code")
		return
	}
	middleware.RespondSuccess(c, code)
}

func (h *AdminCodeHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid code id")
		return
	}
	database.Store.AccessCodes.Delete(uint(id))
	middleware.RespondSuccess(c, nil)
}

func (h *AdminCodeHandler) Stats(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid code id")
		return
	}

	rec, ok := database.Store.AccessCodes.FindByID(uint(id))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "code not found")
		return
	}
	code := database.Store.AccessCodes.ToModel(rec)

	middleware.RespondSuccess(c, gin.H{
		"code": code.Code, "used_count": code.UsedCount, "max_uses": code.MaxUses,
		"is_active": code.IsActive, "expires_at": code.ExpiresAt,
	})
}

func (h *AdminCodeHandler) generateCode() string {
	bytes := make([]byte, 4)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)[:8]
}
