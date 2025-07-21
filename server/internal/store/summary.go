package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrConcurrentModification = errors.New("concurrent modification detected or balance update failed")
)

type SummaryStore struct {
	db *sql.DB
}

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

type Summary struct {
	ID          uuid.UUID     `json:"id"`
	UserID      *uuid.UUID    `json:"user_id"`
	SourceType  SourceType    `json:"source_type"` // 'url' or 'upload'
	SourceValue string        `json:"source_value"`
	Status      SummaryStatus `json:"status"`
	Transcript  *string       `json:"transcript"`
	Summary     *string       `json:"summary"`
	KeyPoints   *string       `json:"key_points"`
	ErrorMsg    *string       `json:"error_msg"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	CompletedAt *time.Time    `json:"completed_at"`
}

func NewSummaryStore(db *sql.DB) *SummaryStore {
	return &SummaryStore{db: db}
}

func (s *SummaryStore) GetSummaryByID(ctx context.Context, summaryId uuid.UUID) (*Summary, error) {
	query := `
		SELECT
		    s.id,
		    s.user_id,
		    s.source_type,
		    s.source_value,
		    s.status,
		    s.transcript,
		    s.summary,
		    s.key_points,
		    s.error_msg,
		    s.created_at,
		    s.updated_at,
		    s.completed_at,
		FROM
		    summaries u
		WHERE
		    s.id = $1`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	summary := &Summary{}

	err := s.db.QueryRowContext(
		ctx,
		query,
		summaryId,
	).Scan(
		&summary.ID,
		&summary.SourceType,
		&summary.SourceValue,
		&summary.Status,
		&summary.Transcript,
		&summary.Summary,
		&summary.KeyPoints,
		&summary.ErrorMsg,
		&summary.CreatedAt,
		&summary.UpdatedAt,
		&summary.CompletedAt,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}

	return summary, nil
}
