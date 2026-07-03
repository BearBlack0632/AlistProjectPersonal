package handler

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"
	"alist-gateway/service"

	"github.com/gin-gonic/gin"
)

type AdminFolderHandler struct {
	alistClient *service.AlistClient
}

func NewAdminFolderHandler(alistClient *service.AlistClient) *AdminFolderHandler {
	return &AdminFolderHandler{alistClient: alistClient}
}

type createFolderRequest struct {
	Name          string `json:"name" binding:"required"`
	AlistPath     string `json:"alist_path" binding:"required"`
	Description   string `json:"description"`
	IsPublic      bool   `json:"is_public"`
	ParentID      *uint  `json:"parent_id"`
	SortOrder     int    `json:"sort_order"`
	AutoGenCode   bool   `json:"auto_gen_code"`
	CodeMaxUses   int    `json:"code_max_uses"`
	CodeExpiresAt string `json:"code_expires_at"`
}

type updateFolderRequest struct {
	Name        string `json:"name"`
	AlistPath   string `json:"alist_path"`
	Description string `json:"description"`
	IsPublic    *bool  `json:"is_public"`
	SortOrder   *int   `json:"sort_order"`
	Status      string `json:"status" binding:"omitempty,oneof=active disabled"`
}

type visibilityRequest struct {
	Mode string `json:"mode" binding:"required,oneof=all authenticated code_only"`
}

func (h *AdminFolderHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	search := c.Query("search")
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	folders, total := database.Store.Folders.ListFolders(search, page, pageSize)
	middleware.RespondSuccess(c, gin.H{"folders": folders, "total": total, "page": page, "size": pageSize})
}

func (h *AdminFolderHandler) Create(c *gin.Context) {
	var req createFolderRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	folder := &model.Folder{
		Name: req.Name, AlistPath: req.AlistPath, Description: req.Description,
		IsPublic: req.IsPublic, ParentID: req.ParentID, SortOrder: req.SortOrder, Status: "active",
	}
	if err := database.Store.Folders.CreateFolder(folder); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to create folder")
		return
	}

	// Auto-generate access code if requested
	var accessCode *model.AccessCode
	if req.AutoGenCode {
		code := generateAccessCode()
		accessCode = &model.AccessCode{
			Code:      code,
			FolderID:  folder.ID,
			MaxUses:   req.CodeMaxUses,
			IsActive:  true,
			ExpiresAt: parseOptionalTime(req.CodeExpiresAt),
		}
		if uid, ok := c.Get("user_id"); ok {
			accessCode.CreatedBy = uid.(uint)
		}
		if err := database.Store.AccessCodes.CreateAccessCode(accessCode); err != nil {
			middleware.RespondError(c, http.StatusInternalServerError, "folder created but failed to generate access code")
			return
		}
	}

	middleware.RespondCreated(c, gin.H{"folder": folder, "access_code": accessCode})
}

func (h *AdminFolderHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid folder id")
		return
	}

	rec, ok := database.Store.Folders.FindByID(uint(id))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "folder not found")
		return
	}
	folder := database.Store.Folders.ToModel(rec)

	var req updateFolderRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.Name != "" {
		folder.Name = req.Name
	}
	if req.AlistPath != "" {
		folder.AlistPath = req.AlistPath
	}
	if req.Description != "" {
		folder.Description = req.Description
	}
	if req.IsPublic != nil {
		folder.IsPublic = *req.IsPublic
	}
	if req.SortOrder != nil {
		folder.SortOrder = *req.SortOrder
	}
	if req.Status != "" {
		folder.Status = req.Status
	}

	if err := database.Store.Folders.UpdateFolder(&folder); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to update folder")
		return
	}
	middleware.RespondSuccess(c, folder)
}

func (h *AdminFolderHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid folder id")
		return
	}
	database.Store.Folders.Delete(uint(id))
	middleware.RespondSuccess(c, nil)
}

func (h *AdminFolderHandler) GetVisibility(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid folder id")
		return
	}

	vis, err := database.Store.Visibilities.FindByFolderID(uint(id))
	if err != nil {
		// Return default visibility (code_only) when not explicitly set
		middleware.RespondSuccess(c, &model.FolderVisibility{
			FolderID: uint(id),
			Mode:     model.VisibilityCodeOnly,
		})
		return
	}
	middleware.RespondSuccess(c, vis)
}

func (h *AdminFolderHandler) SetVisibility(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid folder id")
		return
	}

	var req visibilityRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	vis := &model.FolderVisibility{
		FolderID: uint(id),
		Mode:     model.VisibilityMode(req.Mode),
	}
	if err := database.Store.Visibilities.SetVisibility(vis); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to set visibility")
		return
	}
	middleware.RespondSuccess(c, vis)
}

func (h *AdminFolderHandler) Files(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid folder id")
		return
	}

	rec, ok := database.Store.Folders.FindByID(uint(id))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "folder not found")
		return
	}
	folder := database.Store.Folders.ToModel(rec)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	files, err := h.alistClient.ListFiles(extractAlistPath(folder.AlistPath), page, pageSize)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to list files")
		return
	}
	middleware.RespondSuccess(c, files)
}

func generateAccessCode() string {
	bytes := make([]byte, 4)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)[:8]
}
