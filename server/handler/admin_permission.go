package handler

import (
	"net/http"
	"strconv"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"
	"alist-gateway/store"

	"github.com/gin-gonic/gin"
)

type AdminPermissionHandler struct{}

func NewAdminPermissionHandler() *AdminPermissionHandler { return &AdminPermissionHandler{} }

type createPermRequest struct {
	UserID     uint   `json:"user_id" binding:"required"`
	FolderID   uint   `json:"folder_id" binding:"required"`
	Permission string `json:"permission" binding:"omitempty,oneof=read write admin"`
}

type updatePermRequest struct {
	Permission string `json:"permission" binding:"required,oneof=read write admin"`
}

func (h *AdminPermissionHandler) Create(c *gin.Context) {
	var req createPermRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	perm := &model.UserFolderPermission{
		UserID:     req.UserID,
		FolderID:   req.FolderID,
		Permission: model.PermissionLevel(req.Permission),
	}
	if perm.Permission == "" {
		perm.Permission = model.PermRead
	}
	if uid, ok := c.Get("user_id"); ok {
		perm.GrantedBy = uid.(uint)
	}

	if err := database.Store.Permissions.CreatePermission(perm); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to create permission")
		return
	}
	middleware.RespondCreated(c, perm)
}

func (h *AdminPermissionHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid permission id")
		return
	}

	rec, ok := database.Store.Permissions.FindByID(uint(id))
	if !ok {
		middleware.RespondError(c, http.StatusNotFound, "permission not found")
		return
	}
	perm := database.Store.Permissions.ToModel(rec)

	var req updatePermRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	perm.Permission = model.PermissionLevel(req.Permission)
	rec2 := store.StructToMap(perm)
	delete(rec2, "id")
	if _, ok := database.Store.Permissions.Update(perm.ID, rec2); !ok {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to update permission")
		return
	}
	middleware.RespondSuccess(c, perm)
}

func (h *AdminPermissionHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid permission id")
		return
	}
	database.Store.Permissions.Delete(uint(id))
	middleware.RespondSuccess(c, nil)
}
