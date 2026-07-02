package handler

import (
	"net/http"

	"alist-gateway/middleware"
	"alist-gateway/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type registerRequest struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=6,max=128"`
}

// Login handles user login
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid request: username and password required")
		return
	}

	result, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		middleware.RespondError(c, http.StatusUnauthorized, err.Error())
		return
	}

	middleware.RespondSuccess(c, result)
}

// Register handles user registration
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid request: username (3-64 chars) and password (6-128 chars) required")
		return
	}

	user, err := h.authService.Register(req.Username, req.Password)
	if err != nil {
		middleware.RespondError(c, http.StatusConflict, err.Error())
		return
	}

	middleware.RespondCreated(c, user)
}

// Logout handles user logout
func (h *AuthHandler) Logout(c *gin.Context) {
	// JWT is stateless, client just needs to discard the token
	middleware.RespondSuccess(c, gin.H{"message": "logged out"})
}

// Me returns the current user info
func (h *AuthHandler) Me(c *gin.Context) {
	user, _ := c.Get("current_user")
	middleware.RespondSuccess(c, user)
}

// Refresh refreshes the JWT token
func (h *AuthHandler) Refresh(c *gin.Context) {
	header := c.GetHeader("Authorization")
	if header == "" {
		middleware.RespondError(c, http.StatusUnauthorized, "missing authorization header")
		return
	}

	tokenStr := ""
	if len(header) > 7 && header[:7] == "Bearer " {
		tokenStr = header[7:]
	} else {
		middleware.RespondError(c, http.StatusUnauthorized, "invalid authorization format")
		return
	}

	result, err := h.authService.RefreshToken(tokenStr)
	if err != nil {
		middleware.RespondError(c, http.StatusUnauthorized, err.Error())
		return
	}

	middleware.RespondSuccess(c, result)
}
