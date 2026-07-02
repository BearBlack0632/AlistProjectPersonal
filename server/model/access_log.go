package model

import "time"

type AccessLog struct {
	ID         uint      `json:"id"`
	UserID     *uint     `json:"user_id"`
	FolderID   *uint     `json:"folder_id"`
	Action     string    `json:"action"`
	FilePath   string    `json:"file_path"`
	IPAddress  string    `json:"ip_address"`
	UserAgent  string    `json:"user_agent"`
	StatusCode int       `json:"status_code"`
	CreatedAt  time.Time `json:"created_at"`
}
