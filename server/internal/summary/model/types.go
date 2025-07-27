package model

import (
	"time"

	"github.com/google/uuid"
)

type SummaryStatus string

const (
	StatusPending    SummaryStatus = "pending"
	StatusProcessing SummaryStatus = "processing"
	StatusCompleted  SummaryStatus = "completed"
	StatusFailed     SummaryStatus = "failed"
)

type SourceType string

const (
	SourceUrl    SourceType = "url"
	SourceUpload SourceType = "upload"
)

// summary represents a summary record
type Summary struct {
	ID            uuid.UUID `json:"id"`
	ContentItemID uuid.UUID `json:"content_item_id"`
	UserID        uuid.UUID `json:"user_id"`

	SummaryType  string `json:"summary_type"` // e.g. "brief", "detailed"
	CustomPrompt string `json:"custom_prompt,omitempty"`
	TargetLength string `json:"target_length"` // e.g. "short", "medium", "long"

	SummaryText string                 `json:"summary_text"`
	KeyPoints   map[string]interface{} `json:"key_points"`
	Timestamps  map[string]interface{} `json:"timestamps"`

	Status           SummaryStatus `json:"status"`
	WordCount        int           `json:"word_count"`
	GenerationTimeMs int           `json:"generation_time_ms"`
	ModelVersion     string        `json:"model_version"`

	UserRating   *int       `json:"user_rating,omitempty"`
	UserFeedback string     `json:"user_feedback,omitempty"`
	IsFavourite  bool       `json:"is_favourite"`
	IsShared     bool       `json:"is_shared"`
	ShareToken   *uuid.UUID `json:"share_token,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
