package middleware

import (
	"sync"
	"time"
)

// AccountLockout tracks failed login attempts and locks accounts temporarily.
type AccountLockout struct {
	mu             sync.Mutex
	failures       map[string]*loginFailure // keyed by username
	threshold      int                      // max failures before lockout
	lockoutDuration time.Duration
	cleanupInterval time.Duration
}

type loginFailure struct {
	count     int
	lockedAt  time.Time
	lastFail  time.Time
}

// NewAccountLockout creates a new AccountLockout with the given settings.
// threshold: number of consecutive failures before lockout.
// lockoutDuration: how long the account stays locked.
func NewAccountLockout(threshold int, lockoutDuration time.Duration) *AccountLockout {
	al := &AccountLockout{
		failures:        make(map[string]*loginFailure),
		threshold:       threshold,
		lockoutDuration: lockoutDuration,
		cleanupInterval: lockoutDuration,
	}
	go al.cleanup()
	return al
}

// IsLocked returns true if the given username is currently locked out.
func (al *AccountLockout) IsLocked(username string) bool {
	al.mu.Lock()
	defer al.mu.Unlock()

	f, exists := al.failures[username]
	if !exists {
		return false
	}

	if f.count >= al.threshold {
		// Check if lockout period has expired
		if time.Since(f.lockedAt) < al.lockoutDuration {
			return true
		}
		// Lockout expired, reset
		delete(al.failures, username)
		return false
	}

	return false
}

// RecordFailure records a failed login attempt for the given username.
func (al *AccountLockout) RecordFailure(username string) {
	al.mu.Lock()
	defer al.mu.Unlock()

	f, exists := al.failures[username]
	if !exists {
		al.failures[username] = &loginFailure{
			count:    1,
			lastFail: time.Now(),
		}
		return
	}

	// If lockout expired, reset
	if f.count >= al.threshold && time.Since(f.lockedAt) >= al.lockoutDuration {
		f.count = 1
		f.lockedAt = time.Time{}
		f.lastFail = time.Now()
		return
	}

	f.count++
	f.lastFail = time.Now()

	if f.count >= al.threshold && f.lockedAt.IsZero() {
		f.lockedAt = time.Now()
	}
}

// Reset clears the failure count for the given username (called on successful login).
func (al *AccountLockout) Reset(username string) {
	al.mu.Lock()
	defer al.mu.Unlock()
	delete(al.failures, username)
}

// RemainingAttempts returns how many attempts remain before lockout.
func (al *AccountLockout) RemainingAttempts(username string) int {
	al.mu.Lock()
	defer al.mu.Unlock()

	f, exists := al.failures[username]
	if !exists {
		return al.threshold
	}
	if f.count >= al.threshold {
		return 0
	}
	remaining := al.threshold - f.count
	if remaining < 0 {
		return 0
	}
	return remaining
}

// LockoutRemaining returns the remaining lockout duration, or 0 if not locked.
func (al *AccountLockout) LockoutRemaining(username string) time.Duration {
	al.mu.Lock()
	defer al.mu.Unlock()

	f, exists := al.failures[username]
	if !exists {
		return 0
	}
	if f.count < al.threshold {
		return 0
	}
	remaining := al.lockoutDuration - time.Since(f.lockedAt)
	if remaining < 0 {
		return 0
	}
	return remaining
}

// cleanup periodically removes expired entries.
func (al *AccountLockout) cleanup() {
	ticker := time.NewTicker(al.cleanupInterval)
	for range ticker.C {
		al.mu.Lock()
		now := time.Now()
		for username, f := range al.failures {
			// Remove if lockout expired or no recent activity
			if f.count >= al.threshold && now.Sub(f.lockedAt) >= al.lockoutDuration {
				delete(al.failures, username)
			} else if f.count < al.threshold && now.Sub(f.lastFail) >= al.lockoutDuration {
				delete(al.failures, username)
			}
		}
		al.mu.Unlock()
	}
}
