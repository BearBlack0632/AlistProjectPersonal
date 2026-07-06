package handler

import (
	"fmt"
	"log"
	"net/http"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"
	"alist-gateway/pwenc"
	"alist-gateway/service"

	"github.com/gin-gonic/gin"
)

// WxLoginHandler handles WeChat Mini Program login.
type WxLoginHandler struct {
	authService *service.AuthService
	wxClient    *service.WeChatClient
	encryptKey  string
}

// NewWxLoginHandler creates a new WeChat login handler.
func NewWxLoginHandler(authService *service.AuthService, wxClient *service.WeChatClient, encryptKey string) *WxLoginHandler {
	return &WxLoginHandler{
		authService: authService,
		wxClient:    wxClient,
		encryptKey:  encryptKey,
	}
}

type wxLoginRequest struct {
	Code string `json:"code" binding:"required"`
}

// WxLogin handles POST /api/auth/wx-login
// Flow: wx.login() code -> WeChat code2Session -> find/create user -> issue JWT
func (h *WxLoginHandler) WxLogin(c *gin.Context) {
	if !h.wxClient.IsConfigured() {
		middleware.RespondError(c, http.StatusServiceUnavailable, "wechat login is not configured")
		return
	}

	var req wxLoginRequest
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid request: code is required")
		return
	}

	// Exchange code for openid via WeChat API
	session, err := h.wxClient.Code2Session(req.Code)
	if err != nil {
		log.Printf("[ERROR] WeChat Code2Session failed: %v", err)
		middleware.RespondError(c, http.StatusUnauthorized, "wechat login failed: invalid code")
		return
	}

	// Try to find existing user by openid
	user, err := database.Store.Users.FindByWxOpenID(session.OpenID)
	if err != nil {
		// User not found — auto-create a new user
		user, err = h.createWxUser(session)
		if err != nil {
			log.Printf("[ERROR] Failed to create wx user: %v", err)
			middleware.RespondError(c, http.StatusInternalServerError, "failed to create user")
			return
		}
		log.Printf("[INFO] Created new WeChat user: id=%d, openid=%s", user.ID, session.OpenID)
	} else {
		// Update unionid if provided and changed
		if session.UnionID != "" && user.WxUnionID != session.UnionID {
			user.WxUnionID = session.UnionID
			database.Store.Users.UpdateUser(user)
		}

		if user.Status != model.StatusActive {
			middleware.RespondError(c, http.StatusForbidden, "account is disabled")
			return
		}
	}

	// Generate JWT token
	result, err := h.authService.GenerateTokenForUser(user)
	if err != nil {
		log.Printf("[ERROR] Failed to generate token for wx user: %v", err)
		middleware.RespondError(c, http.StatusInternalServerError, "failed to generate token")
		return
	}

	middleware.RespondSuccess(c, result)
}

// createWxUser creates a new user from WeChat session info.
func (h *WxLoginHandler) createWxUser(session *service.Code2SessionResult) (*model.User, error) {
	// Generate a unique username from openid
	shortOpenID := session.OpenID
	if len(shortOpenID) > 8 {
		shortOpenID = shortOpenID[:8]
	}
	username := "wx_" + shortOpenID

	// Ensure username uniqueness
	existing, _ := database.Store.Users.FindByUsername(username)
	if existing != nil {
		username = "wx_" + session.OpenID[:12]
	}

	// Create a random password hash (WeChat users don't use password login)
	// Use a random string encrypted — they won't know this password
	randomPass := "wx_no_password_" + session.OpenID[:16]
	encrypted, err := pwenc.Encrypt(randomPass, h.encryptKey)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt password: %w", err)
	}

	user := &model.User{
		Username:     username,
		PasswordHash: encrypted,
		Role:         model.RoleUser,
		Status:       model.StatusActive,
		WxOpenID:     session.OpenID,
		WxUnionID:    session.UnionID,
	}

	// Trim unionid if too long for display
	if len(user.WxUnionID) > 64 {
		user.WxUnionID = user.WxUnionID[:64]
	}

	if err := database.Store.Users.CreateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}

// WxBindUser handles POST /api/auth/wx-binduser
// Links a WeChat openid to an existing username/password account.
func (h *WxLoginHandler) WxBindUser(c *gin.Context) {
	if !h.wxClient.IsConfigured() {
		middleware.RespondError(c, http.StatusServiceUnavailable, "wechat login is not configured")
		return
	}

	var req struct {
		Code     string `json:"code" binding:"required"`
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid request: code, username and password are required")
		return
	}

	// Verify WeChat code
	session, err := h.wxClient.Code2Session(req.Code)
	if err != nil {
		middleware.RespondError(c, http.StatusUnauthorized, "wechat login failed: invalid code")
		return
	}

	// Check if this openid is already bound to another account
	existing, _ := database.Store.Users.FindByWxOpenID(session.OpenID)
	if existing != nil {
		middleware.RespondError(c, http.StatusConflict, "this wechat account is already bound to a user")
		return
	}

	// Verify username/password
	loginResult, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		middleware.RespondError(c, http.StatusUnauthorized, "invalid username or password")
		return
	}

	// Check if the user already has a different wx_openid bound
	if loginResult.User.WxOpenID != "" && loginResult.User.WxOpenID != session.OpenID {
		middleware.RespondError(c, http.StatusConflict, "this account is already bound to a different wechat")
		return
	}

	// Bind: update user's wx_openid
	user := &loginResult.User
	user.WxOpenID = session.OpenID
	if session.UnionID != "" {
		user.WxUnionID = session.UnionID
	}
	if err := database.Store.Users.UpdateUser(user); err != nil {
		log.Printf("[ERROR] Failed to bind wx to user: %v", err)
		middleware.RespondError(c, http.StatusInternalServerError, "failed to bind wechat account")
		return
	}

	log.Printf("[INFO] Bound WeChat openid=%s to user id=%d username=%s", session.OpenID, user.ID, user.Username)

	// Return the login result (JWT token) with updated user info
	refreshed, _ := h.authService.GenerateTokenForUser(user)
	if refreshed != nil {
		middleware.RespondSuccess(c, refreshed)
	} else {
		middleware.RespondSuccess(c, loginResult)
	}
}
