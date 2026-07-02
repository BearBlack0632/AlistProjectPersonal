package handler

import (
	"testing"
	"time"
)

func TestAccessHandler_IsFolderUnlocked(t *testing.T) {
	handler := NewAccessHandler()

	userID := uint(1)
	folderID := uint(10)

	// Initially should not be unlocked
	if handler.IsFolderUnlocked(userID, folderID) {
		t.Error("folder should not be unlocked initially")
	}

	// Manually unlock
	handler.mu.Lock()
	if handler.unlocked[userID] == nil {
		handler.unlocked[userID] = make(map[uint]time.Time)
	}
	handler.unlocked[userID][folderID] = time.Now()
	handler.mu.Unlock()

	// Now should be unlocked
	if !handler.IsFolderUnlocked(userID, folderID) {
		t.Error("folder should be unlocked after manual unlock")
	}

	// Different user should not have access
	if handler.IsFolderUnlocked(2, folderID) {
		t.Error("different user should not have access")
	}

	// Different folder should not be unlocked
	if handler.IsFolderUnlocked(userID, 20) {
		t.Error("different folder should not be unlocked")
	}
}

func TestAccessHandler_IsFolderUnlocked_Expired(t *testing.T) {
	handler := NewAccessHandler()

	userID := uint(1)
	folderID := uint(10)

	// Set unlock time to 25 hours ago (beyond 24h expiry)
	handler.mu.Lock()
	if handler.unlocked[userID] == nil {
		handler.unlocked[userID] = make(map[uint]time.Time)
	}
	handler.unlocked[userID][folderID] = time.Now().Add(-25 * time.Hour)
	handler.mu.Unlock()

	// Should be expired
	if handler.IsFolderUnlocked(userID, folderID) {
		t.Error("folder should be expired after 24 hours")
	}
}

func TestNewAccessHandler(t *testing.T) {
	handler := NewAccessHandler()

	if handler.unlocked == nil {
		t.Error("unlocked map should be initialized")
	}

	if len(handler.unlocked) != 0 {
		t.Error("unlocked map should be empty initially")
	}
}
