package handler

import (
	"fmt"
	"net/http"

	"alist-gateway/middleware"
	"alist-gateway/model"
	"alist-gateway/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
	lockout     *middleware.AccountLockout
	ipBlockList *middleware.IPBlockList
}

func NewAuthHandler(authService *service.AuthService, lockout *middleware.AccountLockout, ipBlockList *middleware.IPBlockList) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		lockout:     lockout,
		ipBlockList: ipBlockList,
	}
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type registerRequest struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=8,max=128"`
}

// Login handles user login
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid request: username and password required")
		return
	}

	username := req.Username
	ip := c.ClientIP()

	// Check if account is locked
	if h.lockout.IsLocked(username) {
		remaining := h.lockout.LockoutRemaining(username)
		middleware.RespondError(c, http.StatusTooManyRequests,
			fmt.Sprintf("account is temporarily locked, try again in %s", remaining.Round(1e9)))
		return
	}

	// Check if IP is blocked
	if h.ipBlockList.IsBlocked(ip) {
		middleware.RespondError(c, http.StatusForbidden, "your IP has been temporarily blocked due to too many failed attempts")
		return
	}

	result, err := h.authService.Login(username, req.Password)
	if err != nil {
		// Record failure for both account lockout and IP block
		h.lockout.RecordFailure(username)
		h.ipBlockList.RecordFailure(ip)

		remaining := h.lockout.RemainingAttempts(username)
		msg := err.Error()
		if remaining > 0 && remaining <= 3 {
			msg = fmt.Sprintf("%s (%d attempts remaining before lockout)", msg, remaining)
		}
		middleware.RespondError(c, http.StatusUnauthorized, msg)
		return
	}

	// Success: reset counters
	h.lockout.Reset(username)
	h.ipBlockList.Reset(ip)

	middleware.RespondSuccess(c, result)
}

// Register handles user registration
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid request: username (3-64 chars) and password (8-128 chars) required")
		return
	}

	user, err := h.authService.Register(req.Username, req.Password)
	if err != nil {
		middleware.RespondError(c, http.StatusConflict, err.Error())
		return
	}

	middleware.RespondCreated(c, user.SafeUser())
}

// Logout handles user logout
func (h *AuthHandler) Logout(c *gin.Context) {
	// JWT is stateless, client just needs to discard the token
	middleware.RespondSuccess(c, gin.H{"message": "logged out"})
}

// Me returns the current user info
func (h *AuthHandler) Me(c *gin.Context) {
	user, _ := c.Get("current_user")
	if u, ok := user.(*model.User); ok {
		middleware.RespondSuccess(c, u.SafeUser())
		return
	}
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
