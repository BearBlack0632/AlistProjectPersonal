package model

import "time"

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
