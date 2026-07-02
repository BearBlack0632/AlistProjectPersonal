package service

import (
	"testing"

	"alist-gateway/model"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateToken(t *testing.T) {
	authService := NewAuthService("test-secret", 48)

	user := &model.User{
		ID:       1,
		Username: "testuser",
		Role:     model.RoleUser,
		Status:   model.StatusActive,
	}

	result, err := authService.generateToken(user)
	if err != nil {
		t.Fatalf("generateToken failed: %v", err)
	}

	if result.Token == "" {
		t.Error("token should not be empty")
	}

	if result.User.Username != "testuser" {
		t.Errorf("expected username 'testuser', got '%s'", result.User.Username)
	}

	// Verify token can be parsed
	token, err := jwt.Parse(result.Token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return authService.JWTSecret, nil
	})

	if err != nil {
		t.Fatalf("token parse failed: %v", err)
	}

	if !token.Valid {
		t.Error("token should be valid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatal("claims should be MapClaims")
	}

	if claims["user_id"].(float64) != 1 {
		t.Errorf("expected user_id 1, got %v", claims["user_id"])
	}

	if claims["username"].(string) != "testuser" {
		t.Errorf("expected username 'testuser', got '%s'", claims["username"])
	}

	if claims["role"].(string) != "user" {
		t.Errorf("expected role 'user', got '%s'", claims["role"])
	}
}

func TestNewAuthService(t *testing.T) {
	service := NewAuthService("my-secret", 24)

	if string(service.JWTSecret) != "my-secret" {
		t.Errorf("expected JWTSecret 'my-secret', got '%s'", string(service.JWTSecret))
	}

	if service.JWTExpiryHours != 24 {
		t.Errorf("expected JWTExpiryHours 24, got %d", service.JWTExpiryHours)
	}
}
