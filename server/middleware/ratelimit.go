package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type visitor struct {
	count    int
	lastSeen time.Time
}

type rateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	limit    int
	window   time.Duration
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	rl := &rateLimiter{
		visitors: make(map[string]*visitor),
		limit:    limit,
		window:   window,
	}
	go rl.cleanup()
	return rl
}

func (rl *rateLimiter) cleanup() {
	ticker := time.NewTicker(rl.window)
	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for ip, v := range rl.visitors {
			if now.Sub(v.lastSeen) > rl.window {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// allow checks if the request is allowed and returns (allowed, limit, remaining, resetTime).
func (rl *rateLimiter) allow(ip string) (bool, int, int, time.Time) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	resetTime := now.Add(rl.window)

	v, exists := rl.visitors[ip]
	if !exists {
		rl.visitors[ip] = &visitor{count: 1, lastSeen: now}
		return true, rl.limit, rl.limit - 1, resetTime
	}

	if now.Sub(v.lastSeen) > rl.window {
		v.count = 1
		v.lastSeen = now
		return true, rl.limit, rl.limit - 1, resetTime
	}

	resetTime = v.lastSeen.Add(rl.window)

	if v.count >= rl.limit {
		return false, rl.limit, 0, resetTime
	}

	v.count++
	return true, rl.limit, rl.limit - v.count, resetTime
}

var (
	globalLimiter    = newRateLimiter(100, time.Minute)
	authLimiter      = newRateLimiter(10, time.Minute)
	registerLimiter  = newRateLimiter(5, time.Minute)
	sensitiveLimiter = newRateLimiter(10, time.Minute)
)

// RateLimit is the global rate limiter for all API requests.
func RateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		allowed, limit, remaining, resetTime := globalLimiter.allow(ip)
		setRateLimitHeaders(c, limit, remaining, resetTime)
		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":    http.StatusTooManyRequests,
				"message": "rate limit exceeded",
			})
			return
		}
		c.Next()
	}
}

// AuthRateLimit is the rate limiter for login attempts.
func AuthRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		allowed, limit, remaining, resetTime := authLimiter.allow(ip)
		setRateLimitHeaders(c, limit, remaining, resetTime)
		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":    http.StatusTooManyRequests,
				"message": "too many login attempts",
			})
			return
		}
		c.Next()
	}
}

// RegisterRateLimit is the rate limiter for registration (stricter).
func RegisterRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		allowed, limit, remaining, resetTime := registerLimiter.allow(ip)
		setRateLimitHeaders(c, limit, remaining, resetTime)
		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":    http.StatusTooManyRequests,
				"message": "too many registration attempts",
			})
			return
		}
		c.Next()
	}
}

// SensitiveRateLimit is the rate limiter for sensitive operations (password change, etc.).
func SensitiveRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		allowed, limit, remaining, resetTime := sensitiveLimiter.allow(ip)
		setRateLimitHeaders(c, limit, remaining, resetTime)
		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":    http.StatusTooManyRequests,
				"message": "too many requests for sensitive operation",
			})
			return
		}
		c.Next()
	}
}

func setRateLimitHeaders(c *gin.Context, limit, remaining int, resetTime time.Time) {
	c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
	c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
	c.Header("X-RateLimit-Reset", strconv.FormatInt(resetTime.Unix(), 10))
}
