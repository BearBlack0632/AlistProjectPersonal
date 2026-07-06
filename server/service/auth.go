package service

import (
	"errors"
	"fmt"
	"time"
	"unicode"

	"alist-gateway/database"
	"alist-gateway/model"
	"alist-gateway/pwenc"

	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
	JWTSecret      []byte
	JWTExpiryHours int
	EncryptKey     string // AES-256 hex key for password encryption
}

func NewAuthService(secret string, expiryHours int, encryptKey string) *AuthService {
	return &AuthService{
		JWTSecret:      []byte(secret),
		JWTExpiryHours: expiryHours,
		EncryptKey:     encryptKey,
	}
}

type LoginResult struct {
	Token     string      `json:"token"`
	ExpiresAt time.Time   `json:"expires_at"`
	User      model.User  `json:"user"`
}

func (s *AuthService) Login(username, password string) (*LoginResult, error) {
	user, err := database.Store.Users.FindByUsername(username)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if user.Status != model.StatusActive {
		return nil, errors.New("account is disabled")
	}

	// Support migration: if password_hash is still a bcrypt hash, compare with bcrypt
	if pwenc.IsBcryptHash(user.PasswordHash) {
		// Legacy bcrypt comparison (for migration period)
		if err := pwenc.CompareBcrypt(user.PasswordHash, password); err != nil {
			return nil, errors.New("invalid credentials")
		}
	} else {
		// New AES-encrypted password comparison
		decrypted, err := pwenc.Decrypt(user.PasswordHash, s.EncryptKey)
		if err != nil {
			return nil, errors.New("invalid credentials")
		}
		if decrypted != password {
			return nil, errors.New("invalid credentials")
		}
	}

	return s.generateToken(user)
}

// ValidatePasswordStrength checks that the password meets complexity requirements:
// - Minimum 8 characters
// - At least 2 of: uppercase, lowercase, digits
func ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	if len(password) > 128 {
		return fmt.Errorf("password must be at most 128 characters")
	}

	var hasUpper, hasLower, hasDigit bool
	for _, ch := range password {
		switch {
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsLower(ch):
			hasLower = true
		case unicode.IsDigit(ch):
			hasDigit = true
		}
	}

	categories := 0
	if hasUpper {
		categories++
	}
	if hasLower {
		categories++
	}
	if hasDigit {
		categories++
	}
	if categories < 2 {
		return fmt.Errorf("password must contain at least 2 of: uppercase letters, lowercase letters, digits")
	}
	return nil
}

func (s *AuthService) Register(username, password string) (*model.User, error) {
	if err := ValidatePasswordStrength(password); err != nil {
		return nil, err
	}

	_, err := database.Store.Users.FindByUsername(username)
	if err == nil {
		return nil, errors.New("username already exists")
	}

	encrypted, err := pwenc.Encrypt(password, s.EncryptKey)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username:     username,
		PasswordHash: encrypted,
		Role:         model.RoleUser,
		Status:       model.StatusActive,
	}

	if err := database.Store.Users.CreateUser(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) ValidateToken(tokenStr string) (*model.User, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.JWTSecret, nil
	})
	if err != nil {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	userID := uint(claims["user_id"].(float64))
	rec, ok := database.Store.Users.FindByID(userID)
	if !ok {
		return nil, errors.New("user not found")
	}
	user := database.Store.Users.ToModel(rec)
	if user.Status != model.StatusActive {
		return nil, errors.New("account is disabled")
	}
	return &user, nil
}

func (s *AuthService) RefreshToken(tokenStr string) (*LoginResult, error) {
	user, err := s.ValidateToken(tokenStr)
	if err != nil {
		return nil, err
	}
	return s.generateToken(user)
}

func (s *AuthService) generateToken(user *model.User) (*LoginResult, error) {
	return s.GenerateTokenForUser(user)
}

// GenerateTokenForUser generates a JWT token for the given user (exported for WeChat login).
func (s *AuthService) GenerateTokenForUser(user *model.User) (*LoginResult, error) {
	expiresAt := time.Now().Add(time.Duration(s.JWTExpiryHours) * time.Hour)

	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"role":     string(user.Role),
		"exp":      expiresAt.Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(s.JWTSecret)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Token:     tokenStr,
		ExpiresAt: expiresAt,
		User:      user.SafeUser(),
	}, nil
}
