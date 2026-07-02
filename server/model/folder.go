package model

import "time"

type Folder struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	AlistPath   string    `json:"alist_path"`
	Description string    `json:"description"`
	IsPublic    bool      `json:"is_public"`
	ParentID    *uint     `json:"parent_id"`
	SortOrder   int       `json:"sort_order"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
