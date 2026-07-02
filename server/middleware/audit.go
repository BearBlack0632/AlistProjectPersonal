package middleware

import (
	"alist-gateway/database"
	"alist-gateway/model"

	"github.com/gin-gonic/gin"
)

func AuditLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if c.Request.Method == "GET" && c.Writer.Status() < 400 {
			return
		}

		path := c.Request.URL.Path
		if path == "/api/health" || path == "/api/auth/login" || path == "/api/auth/register" {
			return
		}

		log := &model.AccessLog{
			Action:     c.Request.Method + " " + path,
			IPAddress:  c.ClientIP(),
			UserAgent:  c.Request.UserAgent(),
			StatusCode: c.Writer.Status(),
		}

		if userID, exists := c.Get("user_id"); exists {
			uid := userID.(uint)
			log.UserID = &uid
		}

		database.Store.AccessLogs.CreateLog(log)
	}
}
