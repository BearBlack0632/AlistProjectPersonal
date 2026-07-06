package model

import (
	"fmt"
	"time"

	"alist-gateway/pwenc"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

type UserStatus string

const (
	StatusActive   UserStatus = "active"
	StatusDisabled UserStatus = "disabled"
)

type User struct {
	ID           uint       `json:"id"`
	Username     string     `json:"username"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"password_hash,omitempty"`
	Role         Role       `json:"role"`
	Status       UserStatus `json:"status"`
	WxOpenID     string     `json:"wx_openid,omitempty"`
	WxUnionID    string     `json:"wx_unionid,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// SafeUser returns a copy of the user with sensitive fields removed.
func (u User) SafeUser() User {
	u.PasswordHash = ""
	return u
}

// SafeUsers returns a copy of the user slice with sensitive fields removed.
func SafeUsers(users []User) []User {
	for i := range users {
		users[i] = users[i].SafeUser()
	}
	return users
}

// RevealPassword decrypts the user's password and returns the plaintext.
// Returns an error if the password is still a legacy bcrypt hash or decryption fails.
func (u User) RevealPassword(encryptKey string) (string, error) {
	if pwenc.IsBcryptHash(u.PasswordHash) {
		return "", fmt.Errorf("password is in legacy bcrypt format")
	}
	return pwenc.Decrypt(u.PasswordHash, encryptKey)
}
