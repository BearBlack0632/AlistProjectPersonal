package middleware

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

// ---------- Task 1: Security Headers ----------

// SecurityHeaders adds common security headers to every response.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		// CSP: Vue.js requires 'unsafe-eval' for template compilation;
		// 'unsafe-inline' for styles; frame-ancestors prevents clickjacking.
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

		// Remove Server header to prevent information leakage
		c.Header("Server", "")

		c.Next()
	}
}

// ---------- Task 2: Request Body Limit ----------

// RequestBodyLimit limits the maximum size of request bodies.
// maxBytes is the maximum number of bytes allowed (e.g. 10 << 20 for 10 MB).
func RequestBodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxBytes {
			RespondError(c, http.StatusRequestEntityTooLarge,
				fmt.Sprintf("request body too large (max %d MB)", maxBytes>>20))
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

// ---------- Task 3: Request ID ----------

var requestCounter uint64

// RequestID generates a unique X-Request-ID for every request.
// If the client already sent one, it is reused.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader("X-Request-ID")
		if rid == "" {
			rid = generateRequestID()
		}
		c.Set("request_id", rid)
		c.Header("X-Request-ID", rid)
		c.Next()
	}
}

func generateRequestID() string {
	ts := time.Now().UnixNano()
	seq := atomic.AddUint64(&requestCounter, 1)
	return fmt.Sprintf("%d-%d", ts, seq)
}

// GetRequestID retrieves the request ID from gin context (helper for other middleware).
func GetRequestID(c *gin.Context) string {
	if rid, exists := c.Get("request_id"); exists {
		if s, ok := rid.(string); ok {
			return s
		}
	}
	return ""
}
