package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CORS returns a middleware that handles Cross-Origin Resource Sharing.
// allowedOrigins is a list of permitted origin patterns (e.g. "http://localhost:3000", "https://example.com").
// If allowedOrigins contains "*", all origins are allowed.
// If allowedOrigins is empty, all origins are rejected except localhost (for development).
func CORS(allowedOrigins []string) gin.HandlerFunc {
	allowSet := make(map[string]bool, len(allowedOrigins))
	wildcard := false
	for _, o := range allowedOrigins {
		if o == "*" {
			wildcard = true
			break
		}
		allowSet[strings.TrimRight(o, "/")] = true
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" {
			c.Next()
			return
		}

		origin = strings.TrimRight(origin, "/")

		allowed := wildcard || allowSet[origin]

		// Allow all localhost ports for development
		if !allowed && isLocalhostOrigin(origin) {
			allowed = true
		}

		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    http.StatusForbidden,
				"message": "origin not allowed",
			})
			return
		}

		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-Request-ID")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Max-Age", "86400")
		c.Header("Vary", "Origin")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func isLocalhostOrigin(origin string) bool {
	lower := strings.ToLower(origin)
	if strings.HasPrefix(lower, "http://localhost") {
		rest := lower[len("http://localhost"):]
		return rest == "" || strings.HasPrefix(rest, ":")
	}
	if strings.HasPrefix(lower, "http://127.0.0.1") {
		rest := lower[len("http://127.0.0.1"):]
		return rest == "" || strings.HasPrefix(rest, ":")
	}
	if strings.HasPrefix(lower, "http://[::1]") {
		rest := lower[len("http://[::1]"):]
		return rest == "" || strings.HasPrefix(rest, ":")
	}
	return false
}
