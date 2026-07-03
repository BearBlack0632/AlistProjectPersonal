package handler

import (
	"net/http"
	"strconv"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AdminUserHandler struct{}

func NewAdminUserHandler() *AdminUserHandler {
	return &AdminUserHandler{}
}

type createUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=6,max=128"`
	Email    string `json:"email"`
	Role     string `json:"role" binding:"omitempty,oneof=admin user"`
}

type updateUserRequest struct {
	Email    string `json:"email"`
	Role     string `json:"role" binding:"omitempty,oneof=admin user"`
	Status   string `json:"status" binding:"omitempty,oneof=active disabled"`
	Password string `json:"password"`
}

// List returns paginated user list
func (h *AdminUserHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	search := c.Query("search")
	role := c.Query("role")
	status := c.Query("status")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	users, total := database.Store.Users.ListUsers(search, role, status, page, pageSize)

	middleware.RespondSuccess(c, gin.H{
		"users": model.SafeUsers(users),
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

// Create creates a new user
func (h *AdminUserHandler) Create(c *gin.Context) {
	var req createUserRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	_, err := database.Store.Users.FindByUsername(req.Username)
	if err == nil {
		middleware.RespondError(c, http.StatusConflict, "username already exists")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to hash password")
		return
	}

	role := model.RoleUser
	if req.Role == "admin" {
		role = model.RoleAdmin
	}

	user := &model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hash),
		Role:         role,
		Status:       model.StatusActive,
	}

	if err := database.Store.Users.CreateUser(user); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to create user")
		return
	}

	middleware.RespondCreated(c, user.SafeUser())
}

// Update updates a user
func (h *AdminUserHandler) Update(c *gin.Context) {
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
	existing := database.Store.Users.ToModel(rec)

	var req updateUserRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.Email != "" {
		existing.Email = req.Email
	}
	if req.Role != "" {
		existing.Role = model.Role(req.Role)
	}
	if req.Status != "" {
		existing.Status = model.UserStatus(req.Status)
	}
	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			middleware.RespondError(c, http.StatusInternalServerError, "failed to hash password")
			return
		}
		existing.PasswordHash = string(hash)
	}

	if err := database.Store.Users.UpdateUser(&existing); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to update user")
		return
	}

	middleware.RespondSuccess(c, existing.SafeUser())
}

// Delete deletes a user
func (h *AdminUserHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid user id")
		return
	}

	currentUserID, _ := c.Get("user_id")
	if uint(currentUserID.(uint)) == uint(id) {
		middleware.RespondError(c, http.StatusBadRequest, "cannot delete yourself")
		return
	}

	if !database.Store.Users.Delete(uint(id)) {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to delete user")
		return
	}

	middleware.RespondSuccess(c, nil)
}

// Permissions returns the permissions for a user
func (h *AdminUserHandler) Permissions(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid user id")
		return
	}

	perms := database.Store.Permissions.FindByUserID(uint(id))
	if perms == nil {
		perms = []model.UserFolderPermission{}
	}
	middleware.RespondSuccess(c, perms)
}

// Logs returns the access logs for a user
func (h *AdminUserHandler) Logs(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid user id")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}

	logs, total := database.Store.AccessLogs.FindByUserID(uint(id), page, pageSize)
	if logs == nil {
		logs = []model.AccessLog{}
	}

	middleware.RespondSuccess(c, gin.H{
		"logs":  logs,
		"total": total,
	})
}

// FolderAccess returns all folders with the user's permission status
func (h *AdminUserHandler) FolderAccess(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid user id")
		return
	}

	userID := uint(id)

	// Get all folders
	allFolderRecs := database.Store.Folders.List()

	// Get user's permissions
	perms := database.Store.Permissions.FindByUserID(userID)
	permMap := make(map[uint]model.UserFolderPermission)
	for _, p := range perms {
		permMap[p.FolderID] = p
	}

	type folderAccessItem struct {
		Folder        model.Folder `json:"folder"`
		HasPermission bool         `json:"has_permission"`
		PermissionID  uint         `json:"permission_id"`
		Permission    string       `json:"permission"`
	}

	items := make([]folderAccessItem, 0)
	for _, fRec := range allFolderRecs {
		folder := database.Store.Folders.ToModel(fRec)
		item := folderAccessItem{
			Folder: folder,
		}
		if perm, ok := permMap[folder.ID]; ok {
			item.HasPermission = true
			item.PermissionID = perm.ID
			item.Permission = string(perm.Permission)
		}
		items = append(items, item)
	}

	middleware.RespondSuccess(c, items)
}
