package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/PerrySmithMoss/digestify/internal/summary"
	"github.com/PerrySmithMoss/digestify/internal/summary/model"
	"github.com/PerrySmithMoss/digestify/pkg/hashing"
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
			is_favourite,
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

func (s *SummaryStore) GetOrCreateContentItem(ctx context.Context, mediaURL string, userID *uuid.UUID, source string, contentType string) (uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// compute a hash for deduplication (e.g., SHA256 of URL)
	hashStr := hashing.HashString(mediaURL)

	var contentID uuid.UUID

	// try to find existing content_item by hash
	querySelect := `
        SELECT id FROM content_items
        WHERE content_hash = $1
        LIMIT 1
    `
	err := s.db.QueryRowContext(ctx, querySelect, hashStr).Scan(&contentID)
	if err == nil {
		return contentID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, err
	}

	// not found -> insert new content_item
	queryInsert := `
        INSERT INTO content_items (
            user_id, source, content_type, original_url, content_hash, status, created_at, updated_at
        ) VALUES ($1, 'url', $2, $3, $4, 'pending', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
        RETURNING id
    `
	err = s.db.QueryRowContext(ctx, queryInsert, userID, contentType, mediaURL, hashStr).Scan(&contentID)
	if err != nil {
		return uuid.Nil, err
	}

	return contentID, nil
}

func (r *SummaryStore) GetLatestCompletedSummary(ctx context.Context, contentItemID uuid.UUID, summaryType string) (*model.Summary, error) {
	var summary model.Summary

	err := r.db.QueryRowContext(ctx, `
		SELECT id, content_item_id, summary_text, key_points, timestamps, status, created_at
		FROM summaries
		WHERE content_item_id = $1 AND summary_type = $2 AND status = 'completed'
		ORDER BY created_at DESC
		LIMIT 1;
	`, contentItemID, summaryType).Scan(
		&summary.ID, &summary.ContentItemID, &summary.SummaryText, &summary.KeyPoints, &summary.Timestamps, &summary.Status, &summary.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &summary, nil
}

func (s *SummaryStore) CreateSummary(ctx context.Context, contentItemID uuid.UUID, userID *uuid.UUID, summaryType string) (uuid.UUID, error) {
	query := `INSERT INTO summaries (content_item_id, user_id, summary_type, status)
              VALUES ($1, $2, $3, 'generating') RETURNING id`

	var summaryID uuid.UUID

	err := s.db.QueryRowContext(ctx, query, contentItemID, userID, summaryType).Scan(&summaryID)
	if err != nil {
		return uuid.Nil, err
	}

	return summaryID, nil
}

func (s *SummaryStore) CompleteSummary(
	ctx context.Context,
	summaryID uuid.UUID,
	summaryText string,
	keyPoints map[string]interface{},
	timestamps map[string]interface{},
) error {
	query := `
		UPDATE summaries
		SET summary_text = $1,
		    key_points = $2::jsonb,
		    timestamps = $3::jsonb,
		    status = 'completed',
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
	`

	keyPointsJSON, err := json.Marshal(keyPoints)
	if err != nil {
		return fmt.Errorf("failed to marshal key_points: %w", err)
	}

	timestampsJSON, err := json.Marshal(timestamps)
	if err != nil {
		return fmt.Errorf("failed to marshal timestamps: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err = s.db.ExecContext(ctx, query, summaryText, keyPointsJSON, timestampsJSON, summaryID)
	if err != nil {
		return fmt.Errorf("failed to update summary: %w", err)
	}

	return nil
}

func (s *SummaryStore) FailSummary(ctx context.Context, summaryID uuid.UUID, errorMsg string) error {
	query := `
		UPDATE summaries
		SET status = 'failed',
		    error_message = $2,
		    updated_at = NOW()
		WHERE id = $1
	`

	_, err := s.db.ExecContext(ctx, query, summaryID, errorMsg)
	return err
}
