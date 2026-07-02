package handler

import (
	"testing"
)

func TestAdminCodeHandler_generateCode(t *testing.T) {
	handler := NewAdminCodeHandler()

	code1 := handler.generateCode()
	code2 := handler.generateCode()

	// Code should be 8 characters
	if len(code1) != 8 {
		t.Errorf("expected code length 8, got %d", len(code1))
	}

	if len(code2) != 8 {
		t.Errorf("expected code length 8, got %d", len(code2))
	}

	// Codes should be different (very high probability)
	if code1 == code2 {
		t.Error("two generated codes should be different")
	}

	// Code should be hex (only 0-9, a-f)
	for _, c := range code1 {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Errorf("code should be hex, got invalid char: %c", c)
		}
	}
}

func TestNewAdminCodeHandler(t *testing.T) {
	handler := NewAdminCodeHandler()
	if handler == nil {
		t.Error("handler should not be nil")
	}
}
