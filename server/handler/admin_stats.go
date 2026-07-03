package handler

import (
	"net/http"
	"sort"
	"strconv"

	"alist-gateway/database"
	"alist-gateway/middleware"

	"github.com/gin-gonic/gin"
)

type AdminStatsHandler struct{}

func NewAdminStatsHandler() *AdminStatsHandler { return &AdminStatsHandler{} }

func (h *AdminStatsHandler) Overview(c *gin.Context) {
	userCount := database.Store.Users.Count()
	folderCount := database.Store.Folders.Count()
	codeCount := database.Store.AccessCodes.Count()
	logCount := database.Store.AccessLogs.Count()
	middleware.RespondSuccess(c, gin.H{
		"user_count": userCount, "folder_count": folderCount,
		"code_count": codeCount, "log_count": logCount,
	})
}

func (h *AdminStatsHandler) UserStats(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid user id")
		return
	}

	rec, ok := database.Store.Users.FindByID(uint(id))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "user not found")
		return
	}
	user := database.Store.Users.ToModel(rec)

	logCount := database.Store.AccessLogs.CountWhere("user_id", strconv.FormatUint(uint64(id), 10))
	permCount := len(database.Store.Permissions.FindByUserID(uint(id)))

	middleware.RespondSuccess(c, gin.H{"user": user.SafeUser(), "log_count": logCount, "perm_count": permCount})
}

func (h *AdminStatsHandler) FolderStats(c *gin.Context) {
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

	fidStr := strconv.FormatUint(uint64(id), 10)
	logCount := database.Store.AccessLogs.CountWhere("folder_id", fidStr)
	codeCount := database.Store.AccessCodes.CountWhere("folder_id", fidStr)
	permCount := database.Store.Permissions.CountWhere("folder_id", fidStr)

	middleware.RespondSuccess(c, gin.H{
		"folder": folder, "log_count": logCount, "code_count": codeCount, "perm_count": permCount,
	})
}

func (h *AdminStatsHandler) Logs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}

	allLogs := database.Store.AccessLogs.List()
	total := len(allLogs)
	sort.Slice(allLogs, func(i, j int) bool {
		return allLogs[i]["created_at"] > allLogs[j]["created_at"]
	})

	start := (page - 1) * pageSize
	if start >= len(allLogs) {
		middleware.RespondSuccess(c, gin.H{"logs": []interface{}{}, "total": total, "page": page, "size": pageSize})
		return
	}
	end := start + pageSize
	if end > len(allLogs) {
		end = len(allLogs)
	}

	var logs []interface{}
	for _, r := range allLogs[start:end] {
		logs = append(logs, database.Store.AccessLogs.ToModel(r))
	}

	middleware.RespondSuccess(c, gin.H{"logs": logs, "total": total, "page": page, "size": pageSize})
}
