package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/PerrySmithMoss/digestify/internal/summary/model"
	"github.com/google/uuid"
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrConflict          = errors.New("resource already exists")
	QueryTimeoutDuration = time.Second * 5
)

type HealthChecker interface {
	Ping(ctx context.Context) error
}

type SummariesRepository interface {
	GetSummaryByID(ctx context.Context, summaryId uuid.UUID) (*model.Summary, error)
	GetOrCreateContentItem(ctx context.Context, mediaURL string, userID *uuid.UUID, source string, contentType string) (uuid.UUID, error)
	GetLatestCompletedSummary(ctx context.Context, contentItemID uuid.UUID, summaryType string) (*model.Summary, error)
	CreateSummary(ctx context.Context, contentItemID uuid.UUID, userID *uuid.UUID, summaryType string) (uuid.UUID, error)
	CompleteSummary(ctx context.Context, summaryID uuid.UUID, summaryText string, keyPoints, timestamps map[string]interface{}) error
	FailSummary(ctx context.Context, summaryID uuid.UUID, errorMsg string) error
}

type Storage struct {
	db                  *sql.DB
	SummariesRepository SummariesRepository
}

func NewStorage(db *sql.DB) *Storage {
	return &Storage{
		db:                  db,
		SummariesRepository: NewSummaryStore(db),
	}
}

func (s *Storage) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func withTx(db *sql.DB, ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}
