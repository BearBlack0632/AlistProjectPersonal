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
	"time"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"
	"alist-gateway/service"

	"github.com/gin-gonic/gin"
)

type FilesHandler struct {
	alistClient   *service.AlistClient
	accessHandler *AccessHandler
	tunnelManager *service.TunnelManager
}

func NewFilesHandler(alistClient *service.AlistClient, accessHandler *AccessHandler, tunnelManager *service.TunnelManager) *FilesHandler {
	return &FilesHandler{alistClient: alistClient, accessHandler: accessHandler, tunnelManager: tunnelManager}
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

	// Use ETag-aware listing for HTTP caching
	files, etag, err := h.alistClient.ListFilesETag(alistPath, page, pageSize)
	if err != nil {
		log.Printf("[ERROR] ListFiles failed: folder_id=%d, path=%q, err=%v", folderID, alistPath, err)
		middleware.RespondError(c, http.StatusInternalServerError, fmt.Sprintf("failed to list files: %v", err))
		return
	}

	// Set HTTP caching headers: allow browser to cache for 60s, use ETag for revalidation
	if etag != "" {
		c.Header("ETag", `"`+etag+`"`)
	}
	c.Header("Cache-Control", "public, max-age=60, stale-while-revalidate=30")

	// Support conditional requests: return 304 if client has fresh copy
	if match := c.GetHeader("If-None-Match"); match != "" && etag != "" {
		if match == `"`+etag+`"` {
			c.Status(http.StatusNotModified)
			return
		}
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

	// Cache download URL response (sign tokens valid ~5min)
	c.Header("Cache-Control", "private, max-age=300")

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

	// Cache preview URL response (sign tokens valid ~5min)
	c.Header("Cache-Control", "private, max-age=300")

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

	// P1-1: Clear the server WriteTimeout for this streaming response.
	// The global 30s WriteTimeout would interrupt large video transfers.
	// Rely on client disconnect and StreamClient idle timeout instead.
	rc := http.NewResponseController(c.Writer)
	_ = rc.SetWriteDeadline(time.Time{})

	proxyStart := time.Now()

	resp, err := h.alistClient.ProxyDownload(alistPath, c.Request.Header)
	if err != nil {
		log.Printf("[ERROR] ProxyDownload failed: folder_id=%d, path=%q, err=%v", folderID, alistPath, err)
		middleware.RespondError(c, http.StatusInternalServerError, fmt.Sprintf("failed to proxy file: %v", err))
		return
	}
	defer resp.Body.Close()

	// Determine Content-Type: prefer Alist's, fallback to extension-based detection
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" || contentType == "application/octet-stream" {
		ext := filepath.Ext(path)
		if ext != "" {
			if mt := mime.TypeByExtension(ext); mt != "" {
				contentType = mt
			}
		}
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	c.Header("Content-Type", contentType)

	// Set Content-Disposition for download requests
	if c.Query("download") == "1" {
		fileName := filepath.Base(path)
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	}

	// Forward Range-related headers for video/audio seeking
	if resp.StatusCode == http.StatusPartialContent {
		if cr := resp.Header.Get("Content-Range"); cr != "" {
			c.Header("Content-Range", cr)
		}
		c.Status(http.StatusPartialContent)
	} else {
		c.Status(http.StatusOK)
	}

	// Always advertise Range support for non-download streaming
	if c.Query("download") != "1" {
		c.Header("Accept-Ranges", "bytes")
	}

	// Forward cache-friendly headers
	if v := resp.Header.Get("Last-Modified"); v != "" {
		c.Header("Last-Modified", v)
	}
	if v := resp.Header.Get("ETag"); v != "" {
		c.Header("ETag", v)
	}

	// For non-download streaming (images, video), add browser cache headers
	// so the browser doesn't re-fetch on every page visit
	if c.Query("download") != "1" {
		// Cache proxied content for 1 hour (images/video/audio)
		c.Header("Cache-Control", "public, max-age=3600")
	}

	// P2-1: Forward Content-Length when not in Cloudflare Tunnel mode.
	// In tunnel mode the upstream Content-Length may not match what we deliver
	// due to tunnel encoding, so we keep chunked transfer for safety.
	tunnelActive := false
	if h.tunnelManager != nil {
		running, _ := h.tunnelManager.Status()
		tunnelActive = running
	}
	if cl := resp.Header.Get("Content-Length"); cl != "" && !tunnelActive {
		c.Header("Content-Length", cl)
	}

	// Use a 128KB buffer for efficient streaming
	// Flush every 64KB to balance latency vs throughput
	const bufSize = 128 * 1024
	const flushThreshold = 64 * 1024
	buf := make([]byte, bufSize)
	written := 0
	var streamErr error
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			written += n
			if _, writeErr := c.Writer.Write(buf[:n]); writeErr != nil {
				streamErr = writeErr
				log.Printf("[METRIC] Proxy stream write error: folder_id=%d, path=%q, bytes=%d, duration=%s, err=%v",
					folderID, alistPath, written, time.Since(proxyStart), writeErr)
				break
			}
			if written >= flushThreshold {
				c.Writer.Flush()
				written = 0
			}
		}
		if readErr != nil {
			if written > 0 {
				c.Writer.Flush()
			}
			if readErr != io.EOF {
				streamErr = readErr
				log.Printf("[METRIC] Proxy stream read error: folder_id=%d, path=%q, bytes=%d, duration=%s, err=%v",
					folderID, alistPath, written, time.Since(proxyStart), readErr)
			}
			break
		}
	}

	// P2-6: Transfer metrics logging
	interruption := "complete"
	if streamErr != nil {
		interruption = streamErr.Error()
	}
	log.Printf("[METRIC] Proxy transfer: folder_id=%d, path=%q, bytes=%d, duration=%s, status=%s",
		folderID, alistPath, written, time.Since(proxyStart), interruption)
}

// Redirect returns a 302 redirect to the AList signed download URL,
// allowing the browser to connect directly to AList and bypassing the Gateway proxy.
func (h *FilesHandler) Redirect(c *gin.Context) {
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

	downloadURL, err := h.alistClient.GetDownloadURL(alistPath)
	if err != nil {
		log.Printf("[ERROR] Redirect: GetDownloadURL failed: folder_id=%d, path=%q, err=%v", folderID, alistPath, err)
		middleware.RespondError(c, http.StatusInternalServerError, fmt.Sprintf("failed to get download URL: %v", err))
		return
	}

	c.Redirect(http.StatusFound, downloadURL)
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
