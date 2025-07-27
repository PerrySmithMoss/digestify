package summary

import (
	"context"

	"github.com/PerrySmithMoss/digestify/internal/summary/model"
	"github.com/google/uuid"
)

type SummariesRepository interface {
	GetSummaryByID(ctx context.Context, id uuid.UUID) (*model.Summary, error)
}
