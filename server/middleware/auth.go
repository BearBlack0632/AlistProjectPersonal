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
		header := c.GetHeader("Authorization")
		if header == "" {
			RespondError(c, http.StatusUnauthorized, "missing authorization header")
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		if tokenStr == header {
			RespondError(c, http.StatusUnauthorized, "invalid authorization format")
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
		header := c.GetHeader("Authorization")
		if header == "" {
			c.Next()
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		if tokenStr == header {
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
