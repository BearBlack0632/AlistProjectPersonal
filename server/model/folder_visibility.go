package model

import "time"

type VisibilityMode string

const (
	VisibilityAll           VisibilityMode = "all"
	VisibilityAuthenticated VisibilityMode = "authenticated"
	VisibilityCodeOnly      VisibilityMode = "code_only"
)

type FolderVisibility struct {
	ID        uint           `json:"id"`
	FolderID  uint           `json:"folder_id"`
	Mode      VisibilityMode `json:"mode"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}
