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

type AdminUserHandler struct {
	EncryptKey string // AES-256 hex key for password encryption
}

func NewAdminUserHandler(encryptKey string) *AdminUserHandler {
	return &AdminUserHandler{EncryptKey: encryptKey}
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

	encrypted, err := pwenc.Encrypt(req.Password, h.EncryptKey)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to encrypt password")
		return
	}

	role := model.RoleUser
	if req.Role == "admin" {
		role = model.RoleAdmin
	}

	user := &model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: encrypted,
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
		encrypted, err := pwenc.Encrypt(req.Password, h.EncryptKey)
		if err != nil {
			middleware.RespondError(c, http.StatusInternalServerError, "failed to encrypt password")
			return
		}
		existing.PasswordHash = encrypted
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

// GetPassword decrypts and returns the plaintext password for a user (admin only).
func (h *AdminUserHandler) GetPassword(c *gin.Context) {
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

	if user.PasswordHash == "" {
		middleware.RespondError(c, http.StatusNotFound, "no password set")
		return
	}

	// Check if password is still a legacy bcrypt hash
	if pwenc.IsBcryptHash(user.PasswordHash) {
		middleware.RespondError(c, http.StatusConflict, "password is still in legacy format; user must login to trigger migration")
		return
	}

	plaintext, err := pwenc.Decrypt(user.PasswordHash, h.EncryptKey)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to decrypt password")
		return
	}

	middleware.RespondSuccess(c, gin.H{
		"password": plaintext,
	})
}
