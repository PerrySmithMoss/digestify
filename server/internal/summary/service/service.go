package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/PerrySmithMoss/digestify/internal/store"
	"github.com/PerrySmithMoss/digestify/internal/summary/model"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/media"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/summarisers"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/transcribers"
	"github.com/PerrySmithMoss/digestify/pkg/mqhelpers"
	"github.com/google/uuid"
)

var (
	ErrSummaryNotFound = errors.New("summary not found")
)

type SummaryService struct {
	Repo           store.SummariesRepository
	Publisher      mqhelpers.Publisher
	Transcriber    transcribers.Transcriber
	Summariser     summarisers.Summariser
	MediaInspector media.MediaInspector
}

func NewSummaryService(
	repo store.SummariesRepository,
	pub mqhelpers.Publisher,
	transcriber transcribers.Transcriber,
	summarizer summarisers.Summariser,
	inspector media.MediaInspector,
) *SummaryService {
	if pub == nil {
		pub = &mqhelpers.NoopPublisher{}
	}
	return &SummaryService{
		Repo:           repo,
		Publisher:      pub,
		Transcriber:    transcriber,
		Summariser:     summarizer,
		MediaInspector: inspector,
	}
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
	UserID    *string   `json:"user_id"`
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

	duration, err := s.MediaInspector.GetDuration(ctx, job.MediaURL)
	if err != nil {
		return s.Repo.FailSummary(ctx, job.SummaryID, "failed to inspect media duration")
	}

	maxFreeDuration := 10 * time.Minute
	if job.UserID == nil && duration > maxFreeDuration {
		return s.Repo.FailSummary(ctx, job.SummaryID, "Only paid users can summarise videos longer than 10 minutes")
	}

	transcript, err := s.Transcriber.Transcribe(ctx, job.MediaURL)
	if err != nil {
		return err
	}

	summary, err := s.Summariser.Generate(ctx, transcript)
	if err != nil {
		return err
	}

	summaryText := summary.SummaryText
	keyPointsMap := map[string]interface{}{
		"points": summary.KeyPoints,
	}
	timestampsMap := map[string]interface{}{
		"timestamps": summary.Timestamps,
	}

	return s.Repo.CompleteSummary(ctx, job.SummaryID, summaryText, keyPointsMap, timestampsMap)
}
