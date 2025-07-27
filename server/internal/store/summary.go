package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/PerrySmithMoss/digestify/internal/summary"
	"github.com/PerrySmithMoss/digestify/internal/summary/model"
	"github.com/google/uuid"
)

type SummaryStore struct {
	db *sql.DB
}

func NewSummaryStore(db *sql.DB) summary.SummariesRepository {
	return &SummaryStore{db: db}
}

func (s *SummaryStore) GetSummaryByID(ctx context.Context, summaryId uuid.UUID) (*model.Summary, error) {
	query := `
		SELECT
			id,
			content_item_id,
			user_id,
			summary_type,
			custom_prompt,
			target_length,
			summary_text,
			key_points,
			timestamps,
			status,
			word_count,
			generation_time_ms,
			model_version,
			user_rating,
			user_feedback,
			is_favorite,
			is_shared,
			share_token,
			created_at,
			updated_at
		FROM summaries
		WHERE id = $1
	`

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var sSummary model.Summary

	err := s.db.QueryRowContext(ctx, query, summaryId).Scan(
		&sSummary.ID,
		&sSummary.ContentItemID,
		&sSummary.UserID,
		&sSummary.SummaryType,
		&sSummary.CustomPrompt,
		&sSummary.TargetLength,
		&sSummary.SummaryText,
		&sSummary.KeyPoints,
		&sSummary.Timestamps,
		&sSummary.Status,
		&sSummary.WordCount,
		&sSummary.GenerationTimeMs,
		&sSummary.ModelVersion,
		&sSummary.UserRating,
		&sSummary.UserFeedback,
		&sSummary.IsFavourite,
		&sSummary.IsShared,
		&sSummary.ShareToken,
		&sSummary.CreatedAt,
		&sSummary.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &sSummary, nil
}
