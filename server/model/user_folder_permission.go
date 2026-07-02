package model

import "time"

type PermissionLevel string

const (
	PermRead  PermissionLevel = "read"
	PermWrite PermissionLevel = "write"
	PermAdmin PermissionLevel = "admin"
)

type UserFolderPermission struct {
	ID         uint            `json:"id"`
	UserID     uint            `json:"user_id"`
	FolderID   uint            `json:"folder_id"`
	Permission PermissionLevel `json:"permission"`
	GrantedBy  uint            `json:"granted_by"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}
