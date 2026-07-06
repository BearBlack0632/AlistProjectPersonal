package model

import "time"

type FeedbackCategory string

const (
	FeedbackBug      FeedbackCategory = "bug"
	FeedbackFeature  FeedbackCategory = "feature"
	FeedbackOther    FeedbackCategory = "other"
)

type FeedbackStatus string

const (
	FeedbackOpen       FeedbackStatus = "open"
	FeedbackInProgress FeedbackStatus = "in_progress"
	FeedbackResolved   FeedbackStatus = "resolved"
	FeedbackClosed     FeedbackStatus = "closed"
)

type Feedback struct {
	ID          uint             `json:"id"`
	UserID      uint             `json:"user_id"`
	Username    string           `json:"username"`
	Category    FeedbackCategory `json:"category"`
	Title       string           `json:"title"`
	Description string           `json:"description"`
	Status      FeedbackStatus   `json:"status"`
	AdminReply  string           `json:"admin_reply"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}
