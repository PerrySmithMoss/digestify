package summary

import (
	"context"

	"github.com/PerrySmithMoss/digestify/internal/summary/model"
	"github.com/google/uuid"
)

type SummariesRepository interface {
	GetSummaryByID(ctx context.Context, id uuid.UUID) (*model.Summary, error)
	GetOrCreateContentItem(ctx context.Context, mediaURL string, userID *uuid.UUID, source string, contentType string) (uuid.UUID, error)
	GetLatestCompletedSummary(ctx context.Context, contentItemID uuid.UUID, summaryType string) (*model.Summary, error)
	CreateSummary(ctx context.Context, contentItemID uuid.UUID, userID *uuid.UUID, summaryType string) (uuid.UUID, error)
	CompleteSummary(ctx context.Context, summaryID uuid.UUID, summaryText string, keyPoints, timestamps map[string]interface{}) error
	FailSummary(ctx context.Context, summaryID uuid.UUID, errorMsg string) error
}
