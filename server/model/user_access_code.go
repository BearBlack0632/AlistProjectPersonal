package model

import "time"

type UserAccessCode struct {
	ID           uint      `json:"id"`
	UserID       uint      `json:"user_id"`
	AccessCodeID uint      `json:"access_code_id"`
	FolderID     uint      `json:"folder_id"` // Denormalized for fast folder-based lookup
	CreatedAt    time.Time `json:"created_at"`
}
