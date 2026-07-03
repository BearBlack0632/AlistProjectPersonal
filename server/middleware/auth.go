package middleware

import (
	"net/http"
	"strings"

	"alist-gateway/model"
	"alist-gateway/service"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenStr string

		// Try Authorization header first
		header := c.GetHeader("Authorization")
		if header != "" {
			tokenStr = strings.TrimPrefix(header, "Bearer ")
			if tokenStr == header {
				RespondError(c, http.StatusUnauthorized, "invalid authorization format")
				return
			}
		} else if t := c.Query("_t"); t != "" {
			// Fallback: accept token from query parameter (for <video>, <img>, window.open)
			tokenStr = t
		} else {
			RespondError(c, http.StatusUnauthorized, "missing authorization header")
			return
		}

		user, err := authService.ValidateToken(tokenStr)
		if err != nil {
			RespondError(c, http.StatusUnauthorized, err.Error())
			return
		}

		c.Set("current_user", user)
		c.Set("user_id", user.ID)
		c.Set("user_role", user.Role)
		c.Next()
	}
}

func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("user_role")
		if !exists || role.(model.Role) != model.RoleAdmin {
			RespondError(c, http.StatusForbidden, "admin access required")
			return
		}
		c.Next()
	}
}

func OptionalAuth(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenStr string

		header := c.GetHeader("Authorization")
		if header != "" {
			tokenStr = strings.TrimPrefix(header, "Bearer ")
			if tokenStr == header {
				c.Next()
				return
			}
		} else if t := c.Query("_t"); t != "" {
			tokenStr = t
		} else {
			c.Next()
			return
		}

		user, err := authService.ValidateToken(tokenStr)
		if err == nil {
			c.Set("current_user", user)
			c.Set("user_id", user.ID)
			c.Set("user_role", user.Role)
		}
		c.Next()
	}
}
