package service

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/PerrySmithMoss/digestify/internal/store"
	"github.com/PerrySmithMoss/digestify/internal/summary/model"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/summarisers"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/transcribers"
	"github.com/PerrySmithMoss/digestify/pkg/mqhelpers"
	"github.com/google/uuid"
)

var (
	ErrSummaryNotFound = errors.New("summary not found")
)

type SummaryService struct {
	Repo        store.SummariesRepository
	Publisher   mqhelpers.Publisher
	Transcriber transcribers.Transcriber
	Summariser  summarisers.Summariser
}

func NewSummaryService(repo store.SummariesRepository, pub mqhelpers.Publisher, transcriber transcribers.Transcriber,
	summarizer summarisers.Summariser) *SummaryService {
	if pub == nil {
		pub = &mqhelpers.NoopPublisher{}
	}
	return &SummaryService{Repo: repo, Publisher: pub}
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

type SummaryJob struct {
	SummaryID uuid.UUID `json:"summary_id"`
	MediaURL  string    `json:"media_url"`
}

func (s *SummaryService) EnqueueSummaryJob(ctx context.Context, summaryID uuid.UUID, mediaURL string) error {
	job := SummaryJob{
		SummaryID: summaryID,
		MediaURL:  mediaURL,
	}

	body, err := json.Marshal(job)
	if err != nil {
		return err
	}

	return s.Publisher.Publish(ctx, body)
}

func (s *SummaryService) HandleSummaryJob(job SummaryJob) error {
	ctx := context.Background()

	transcript, err := s.Transcriber.Transcribe(ctx, job.MediaURL)
	if err != nil {
		return err
	}

	summaryText, keyPoints, timestamps, err := s.Summariser.Generate(ctx, transcript)
	if err != nil {
		return err
	}

	return s.Repo.CompleteSummary(context.Background(), job.SummaryID, summaryText, keyPoints, timestamps)
}
