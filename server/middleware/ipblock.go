package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// IPBlockList tracks IPs that have exceeded the login failure threshold
// and blocks them for a configurable duration.
type IPBlockList struct {
	mu              sync.Mutex
	blocked         map[string]*blockEntry
	threshold       int           // failures within window before blocking
	window          time.Duration // sliding window for counting failures
	blockDuration   time.Duration // how long to block
	failureCounts   map[string]*failureWindow
}

type blockEntry struct {
	blockedAt time.Time
}

type failureWindow struct {
	count     int
	firstFail time.Time
}

// NewIPBlockList creates a new IPBlockList.
func NewIPBlockList(threshold int, window, blockDuration time.Duration) *IPBlockList {
	bl := &IPBlockList{
		blocked:       make(map[string]*blockEntry),
		failureCounts: make(map[string]*failureWindow),
		threshold:     threshold,
		window:        window,
		blockDuration: blockDuration,
	}
	go bl.cleanup()
	return bl
}

// IsBlocked returns true if the given IP is currently blocked.
func (bl *IPBlockList) IsBlocked(ip string) bool {
	bl.mu.Lock()
	defer bl.mu.Unlock()

	entry, exists := bl.blocked[ip]
	if !exists {
		return false
	}

	if time.Since(entry.blockedAt) >= bl.blockDuration {
		delete(bl.blocked, ip)
		return false
	}
	return true
}

// RecordFailure records a login failure for the given IP.
// If the threshold is exceeded, the IP gets blocked.
func (bl *IPBlockList) RecordFailure(ip string) {
	bl.mu.Lock()
	defer bl.mu.Unlock()

	fw, exists := bl.failureCounts[ip]
	now := time.Now()

	if !exists || now.Sub(fw.firstFail) > bl.window {
		// Reset window
		bl.failureCounts[ip] = &failureWindow{
			count:     1,
			firstFail: now,
		}
		return
	}

	fw.count++
	if fw.count >= bl.threshold {
		bl.blocked[ip] = &blockEntry{blockedAt: now}
		delete(bl.failureCounts, ip)
	}
}

// Reset clears the failure count for the given IP (called on successful login).
func (bl *IPBlockList) Reset(ip string) {
	bl.mu.Lock()
	defer bl.mu.Unlock()
	delete(bl.failureCounts, ip)
}

// Unblock manually removes an IP from the block list.
func (bl *IPBlockList) Unblock(ip string) {
	bl.mu.Lock()
	defer bl.mu.Unlock()
	delete(bl.blocked, ip)
	delete(bl.failureCounts, ip)
}

// BlockedIPs returns a list of currently blocked IPs.
func (bl *IPBlockList) BlockedIPs() []string {
	bl.mu.Lock()
	defer bl.mu.Unlock()

	now := time.Now()
	var result []string
	for ip, entry := range bl.blocked {
		if now.Sub(entry.blockedAt) < bl.blockDuration {
			result = append(result, ip)
		}
	}
	return result
}

// IPBlockMiddleware returns a gin middleware that checks if the client IP is blocked.
func (bl *IPBlockList) IPBlockMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if bl.IsBlocked(ip) {
			RespondError(c, http.StatusForbidden, "your IP has been temporarily blocked due to too many failed attempts")
			return
		}
		c.Next()
	}
}

// cleanup periodically removes expired blocks and stale failure counts.
func (bl *IPBlockList) cleanup() {
	ticker := time.NewTicker(bl.blockDuration / 2)
	for range ticker.C {
		bl.mu.Lock()
		now := time.Now()
		for ip, entry := range bl.blocked {
			if now.Sub(entry.blockedAt) >= bl.blockDuration {
				delete(bl.blocked, ip)
			}
		}
		for ip, fw := range bl.failureCounts {
			if now.Sub(fw.firstFail) > bl.window {
				delete(bl.failureCounts, ip)
			}
		}
		bl.mu.Unlock()
	}
}
