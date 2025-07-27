package service

import (
	"context"
	"errors"
	"log"

	"github.com/PerrySmithMoss/digestify/internal/store"
	"github.com/PerrySmithMoss/digestify/internal/summary/model"
	"github.com/google/uuid"
)

var (
	ErrSummaryNotFound = errors.New("summary not found")
)

type SummaryService struct {
	Repo store.SummariesRepository
}

func NewSummaryService(repo store.SummariesRepository) *SummaryService {
	return &SummaryService{Repo: repo}
}

func (s *SummaryService) GetSummaryByID(ctx context.Context, id uuid.UUID) (*model.Summary, error) {
	summary, err := s.Repo.GetSummaryByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrSummaryNotFound
		}
		return nil, err
	}

	return summary, nil
}

func (s *SummaryService) ProcessTask(data []byte) error {
	// TODO: Unmarshal the task and perform the summarisation logic
	log.Println("ProcessTask called with data:", string(data))

	// Example: Save to DB or kick off a summarisation pipeline
	return nil
}
