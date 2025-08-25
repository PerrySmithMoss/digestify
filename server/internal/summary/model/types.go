package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// SummaryStatus corresponds to summary_statuses table
type SummaryStatus string

const (
	StatusGenerating SummaryStatus = "generating"
	StatusCompleted  SummaryStatus = "completed"
	StatusFailed     SummaryStatus = "failed"
)

// SummaryType corresponds to summary_types table
type SummaryType string

const (
	TypeBrief        SummaryType = "brief"
	TypeDetailed     SummaryType = "detailed"
	TypeBulletPoints SummaryType = "bullet_points"
	TypeKeyQuotes    SummaryType = "key_quotes"
	TypeCustom       SummaryType = "custom"
)

// Summary represents the summaries table
type Summary struct {
	ID            uuid.UUID  `json:"id"`
	ContentItemID uuid.UUID  `json:"content_item_id"`
	UserID        *uuid.UUID `json:"user_id,omitempty"` // pointer allows nil for unauthenticated users

	SummaryType  SummaryType `json:"summary_type"`
	CustomPrompt *string     `json:"custom_prompt,omitempty"`
	TargetLength string      `json:"target_length"` // short | medium | long

	SummaryText string          `json:"summary_text"`
	KeyPoints   json.RawMessage `json:"key_points,omitempty"` // JSONB in DB
	Timestamps  json.RawMessage `json:"timestamps,omitempty"` // JSONB in DB

	Status       SummaryStatus `json:"status"`
	ErrorMessage *string       `json:"error_message,omitempty"`

	WordCount        *int    `json:"word_count,omitempty"`
	GenerationTimeMs *int    `json:"generation_time_ms,omitempty"`
	ModelVersion     *string `json:"model_version,omitempty"`

	UserRating   *int       `json:"user_rating,omitempty"`
	UserFeedback *string    `json:"user_feedback,omitempty"`
	IsFavourite  bool       `json:"is_favourite"`
	IsShared     bool       `json:"is_shared"`
	ShareToken   *uuid.UUID `json:"share_token,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
