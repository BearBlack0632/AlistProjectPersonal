package handler

import (
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"
	"alist-gateway/service"

	"github.com/gin-gonic/gin"
)

type FilesHandler struct {
	alistClient   *service.AlistClient
	accessHandler *AccessHandler
}

func NewFilesHandler(alistClient *service.AlistClient, accessHandler *AccessHandler) *FilesHandler {
	return &FilesHandler{alistClient: alistClient, accessHandler: accessHandler}
}

// extractAlistPath extracts the path portion from an alist_path value.
// Handles both "/baidu" and "http://localhost:5244/baidu" formats.
func extractAlistPath(raw string) string {
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		u, err := url.Parse(raw)
		if err == nil && u.Path != "" {
			return u.Path
		}
	}
	return raw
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

	alistPath := extractAlistPath(folder.AlistPath)
	if path != "/" && path != "" {
		alistPath = strings.TrimRight(alistPath, "/") + "/" + strings.TrimLeft(path, "/")
	}

	log.Printf("[DEBUG] ListFiles: folder_id=%d, raw_alist_path=%q, resolved_path=%q", folderID, folder.AlistPath, alistPath)

	files, err := h.alistClient.ListFiles(alistPath, page, pageSize)
	if err != nil {
		log.Printf("[ERROR] ListFiles failed: folder_id=%d, path=%q, err=%v", folderID, alistPath, err)
		middleware.RespondError(c, http.StatusInternalServerError, fmt.Sprintf("failed to list files: %v", err))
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

	alistPath := extractAlistPath(folder.AlistPath) + "/" + strings.TrimLeft(path, "/")
	file, err := h.alistClient.GetFileDetail(alistPath)
	if err != nil {
		log.Printf("[ERROR] GetFileDetail failed: folder_id=%d, path=%q, err=%v", folderID, alistPath, err)
		middleware.RespondError(c, http.StatusInternalServerError, fmt.Sprintf("failed to get file info: %v", err))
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

	alistPath := extractAlistPath(folder.AlistPath) + "/" + strings.TrimLeft(path, "/")
	url, err := h.alistClient.GetDownloadURL(alistPath)
	if err != nil {
		log.Printf("[ERROR] GetDownloadURL failed: folder_id=%d, path=%q, err=%v", folderID, alistPath, err)
		middleware.RespondError(c, http.StatusInternalServerError, fmt.Sprintf("failed to get download URL: %v", err))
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

	alistPath := extractAlistPath(folder.AlistPath) + "/" + strings.TrimLeft(path, "/")
	url, err := h.alistClient.GetDownloadURL(alistPath)
	if err != nil {
		log.Printf("[ERROR] GetPreviewURL failed: folder_id=%d, path=%q, err=%v", folderID, alistPath, err)
		middleware.RespondError(c, http.StatusInternalServerError, fmt.Sprintf("failed to get preview URL: %v", err))
		return
	}

	middleware.RespondSuccess(c, gin.H{"url": url})
}

// Proxy streams a file from Alist through the Gateway, supporting Range requests
// for video/audio seeking. This avoids exposing the internal Alist URL to the browser.
func (h *FilesHandler) Proxy(c *gin.Context) {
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

	alistPath := extractAlistPath(folder.AlistPath) + "/" + strings.TrimLeft(path, "/")

	log.Printf("[DEBUG] Proxy: folder_id=%d, alist_path=%q", folderID, alistPath)

	resp, err := h.alistClient.ProxyDownload(alistPath, c.Request.Header)
	if err != nil {
		log.Printf("[ERROR] ProxyDownload failed: folder_id=%d, path=%q, err=%v", folderID, alistPath, err)
		middleware.RespondError(c, http.StatusInternalServerError, fmt.Sprintf("failed to proxy file: %v", err))
		return
	}
	defer resp.Body.Close()

	// Forward relevant headers from Alist response
	for _, key := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "Last-Modified", "ETag"} {
		if v := resp.Header.Get(key); v != "" {
			c.Header(key, v)
		}
	}

	// Set Content-Disposition for download requests
	if c.Query("download") == "1" {
		fileName := filepath.Base(path)
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	} else if ct := resp.Header.Get("Content-Type"); ct == "" || ct == "application/octet-stream" {
		// Try to guess content type for preview (e.g. video/mp4)
		ext := filepath.Ext(path)
		if ext != "" {
			if mimeType := mime.TypeByExtension(ext); mimeType != "" {
				c.Header("Content-Type", mimeType)
			}
		}
	}

	c.Status(resp.StatusCode)
	io.Copy(c.Writer, resp.Body)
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

	// Check if folder was unlocked via access code (in-memory, 24h TTL)
	if h.accessHandler != nil && h.accessHandler.IsFolderUnlocked(uid, folderID) {
		return true
	}

	// Check persistent user <-> access_code bindings
	if uacs := database.Store.UserAccessCodes.FindByUserAndFolder(uid, folderID); len(uacs) > 0 {
		return true
	}

	perms := database.Store.Permissions.FindByUserID(uid)
	for _, p := range perms {
		if p.FolderID == folderID {
			return true
		}
	}

	middleware.RespondError(c, http.StatusForbidden, "access denied")
	return false
}
