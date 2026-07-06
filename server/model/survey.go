package model

import "time"

type SurveyStatus string

const (
	SurveyDraft     SurveyStatus = "draft"
	SurveyPublished SurveyStatus = "published"
	SurveyClosed    SurveyStatus = "closed"
)

type QuestionType string

const (
	QuestionSingleChoice QuestionType = "single_choice"
	QuestionMultiChoice  QuestionType = "multi_choice"
	QuestionText         QuestionType = "text"
	QuestionRating       QuestionType = "rating"
	QuestionDate         QuestionType = "date"
)

type Survey struct {
	ID             uint         `json:"id"`
	Title          string       `json:"title"`
	Description    string       `json:"description"`
	Status         SurveyStatus `json:"status"`
	StartAt        *time.Time   `json:"start_at,omitempty"`
	EndAt          *time.Time   `json:"end_at,omitempty"`
	MaxResponses   int          `json:"max_responses"`
	AllowAnonymous bool         `json:"allow_anonymous"`
	CreatedBy      uint         `json:"created_by"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

type Question struct {
	ID          uint         `json:"id"`
	SurveyID    uint         `json:"survey_id"`
	QuestionType QuestionType `json:"question_type"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Options     string       `json:"options"` // JSON array for choice options
	Required    bool         `json:"required"`
	SortOrder   int          `json:"sort_order"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type SurveyResponse struct {
	ID           uint      `json:"id"`
	SurveyID     uint      `json:"survey_id"`
	UserID       uint      `json:"user_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
	CreatedAt    time.Time `json:"created_at"`
}

type QuestionAnswer struct {
	ID          uint      `json:"id"`
	ResponseID  uint      `json:"response_id"`
	QuestionID  uint      `json:"question_id"`
	AnswerText  string    `json:"answer_text"`
	AnswerValue string    `json:"answer_value"` // For rating/numeric answers
	CreatedAt   time.Time `json:"created_at"`
}
