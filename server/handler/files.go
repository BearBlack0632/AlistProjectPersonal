package handler

import (
	"net/http"
	"strconv"
	"strings"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"
	"alist-gateway/service"

	"github.com/gin-gonic/gin"
)

type FilesHandler struct {
	alistClient *service.AlistClient
}

func NewFilesHandler(alistClient *service.AlistClient) *FilesHandler {
	return &FilesHandler{alistClient: alistClient}
}

// List lists files in a folder with access control
func (h *FilesHandler) List(c *gin.Context) {
	folderID, _ := strconv.ParseUint(c.Query("folder_id"), 10, 64)
	path := c.DefaultQuery("path", "/")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	if folderID == 0 {
		middleware.RespondError(c, http.StatusBadRequest, "folder_id is required")
		return
	}

	if !h.checkAccess(c, uint(folderID)) {
		return
	}

	rec, ok := database.Store.Folders.FindByID(uint(folderID))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "folder not found")
		return
	}
	folder := database.Store.Folders.ToModel(rec)

	alistPath := folder.AlistPath
	if path != "/" && path != "" {
		alistPath = strings.TrimRight(folder.AlistPath, "/") + "/" + strings.TrimLeft(path, "/")
	}

	files, err := h.alistClient.ListFiles(alistPath, page, pageSize)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to list files: "+err.Error())
		return
	}

	middleware.RespondSuccess(c, files)
}

// Info returns file detail
func (h *FilesHandler) Info(c *gin.Context) {
	folderID, _ := strconv.ParseUint(c.Query("folder_id"), 10, 64)
	path := c.Query("path")

	if folderID == 0 || path == "" {
		middleware.RespondError(c, http.StatusBadRequest, "folder_id and path are required")
		return
	}

	if !h.checkAccess(c, uint(folderID)) {
		return
	}

	rec, ok := database.Store.Folders.FindByID(uint(folderID))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "folder not found")
		return
	}
	folder := database.Store.Folders.ToModel(rec)

	alistPath := strings.TrimRight(folder.AlistPath, "/") + "/" + strings.TrimLeft(path, "/")
	file, err := h.alistClient.GetFileDetail(alistPath)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to get file info: "+err.Error())
		return
	}

	middleware.RespondSuccess(c, file)
}

// Download returns download URL
func (h *FilesHandler) Download(c *gin.Context) {
	folderID, _ := strconv.ParseUint(c.Query("folder_id"), 10, 64)
	path := c.Query("path")

	if folderID == 0 || path == "" {
		middleware.RespondError(c, http.StatusBadRequest, "folder_id and path are required")
		return
	}

	if !h.checkAccess(c, uint(folderID)) {
		return
	}

	rec, ok := database.Store.Folders.FindByID(uint(folderID))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "folder not found")
		return
	}
	folder := database.Store.Folders.ToModel(rec)

	alistPath := strings.TrimRight(folder.AlistPath, "/") + "/" + strings.TrimLeft(path, "/")
	url, err := h.alistClient.GetDownloadURL(alistPath)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to get download URL: "+err.Error())
		return
	}

	middleware.RespondSuccess(c, gin.H{"url": url})
}

// Preview returns preview URL
func (h *FilesHandler) Preview(c *gin.Context) {
	folderID, _ := strconv.ParseUint(c.Query("folder_id"), 10, 64)
	path := c.Query("path")

	if folderID == 0 || path == "" {
		middleware.RespondError(c, http.StatusBadRequest, "folder_id and path are required")
		return
	}

	if !h.checkAccess(c, uint(folderID)) {
		return
	}

	rec, ok := database.Store.Folders.FindByID(uint(folderID))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "folder not found")
		return
	}
	folder := database.Store.Folders.ToModel(rec)

	alistPath := strings.TrimRight(folder.AlistPath, "/") + "/" + strings.TrimLeft(path, "/")
	url, err := h.alistClient.GetDownloadURL(alistPath)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to get preview URL: "+err.Error())
		return
	}

	middleware.RespondSuccess(c, gin.H{"url": url})
}

// checkAccess verifies the user has access to the folder
func (h *FilesHandler) checkAccess(c *gin.Context, folderID uint) bool {
	role, exists := c.Get("user_role")
	if exists && role.(model.Role) == model.RoleAdmin {
		return true
	}

	rec, ok := database.Store.Folders.FindByID(folderID)
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "folder not found")
		return false
	}
	folder := database.Store.Folders.ToModel(rec)

	if folder.IsPublic {
		return true
	}

	vis, err := database.Store.Visibilities.FindByFolderID(folderID)
	if err == nil {
		if vis.Mode == model.VisibilityAll {
			return true
		}
		if vis.Mode == model.VisibilityAuthenticated {
			_, hasAuth := c.Get("user_id")
			return hasAuth
		}
	}

	userID, hasAuth := c.Get("user_id")
	if !hasAuth {
		middleware.RespondError(c, http.StatusUnauthorized, "authentication required")
		return false
	}

	uid := userID.(uint)
	perms := database.Store.Permissions.FindByUserID(uid)
	for _, p := range perms {
		if p.FolderID == folderID {
			return true
		}
	}

	middleware.RespondError(c, http.StatusForbidden, "access denied")
	return false
}
