package service

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/PerrySmithMoss/digestify/internal/store"
	"github.com/PerrySmithMoss/digestify/internal/summary/model"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/media"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/sse"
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
	SSEHub         *sse.SSEHub
}

func NewSummaryService(
	repo store.SummariesRepository,
	pub mqhelpers.Publisher,
	transcriber transcribers.Transcriber,
	summarizer summarisers.Summariser,
	inspector media.MediaInspector,
	hub *sse.SSEHub,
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
		SSEHub:         hub,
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

func (s *SummaryService) HandleSummaryJob(ctx context.Context, job SummaryJob) error {
	// --- Inspect media ---
	duration, err := s.MediaInspector.GetDuration(ctx, job.MediaURL)
	if err != nil {
		log.Printf("Failed to inspect media: %v", err)
		return s.Repo.FailSummary(ctx, job.SummaryID, "Failed to inspect media duration")
	}

	maxFreeDuration := 10 * time.Minute
	if job.UserID == nil && duration > maxFreeDuration {
		return s.Repo.FailSummary(ctx, job.SummaryID, "Only paid users can summarise videos longer than 10 minutes")
	}
	s.SSEHub.Send(job.SummaryID, sse.SSEEvent{Progress: 10}) // 10% after inspection

	// --- Transcribe ---
	transcript, err := s.Transcriber.Transcribe(ctx, job.MediaURL)
	if err != nil {
		return err
	}
	s.SSEHub.Send(job.SummaryID, sse.SSEEvent{Progress: 40}) // 40% after transcription

	// --- Summarise ---
	summary, err := s.Summariser.Generate(ctx, transcript)
	if err != nil {
		return err
	}
	s.SSEHub.Send(job.SummaryID, sse.SSEEvent{Progress: 80}) // 80% after summarisation

	// --- Complete summary ---
	summaryText := summary.SummaryText
	keyPointsMap := map[string]interface{}{"points": summary.KeyPoints}
	timestampsMap := map[string]interface{}{"timestamps": summary.Timestamps}

	if err := s.Repo.CompleteSummary(ctx, job.SummaryID, summaryText, keyPointsMap, timestampsMap); err != nil {
		return err
	}

	// 100% when finished
	s.SSEHub.Send(job.SummaryID, sse.SSEEvent{
		Progress:   100,
		Summary:    summary.SummaryText,
		KeyPoints:  summary.KeyPoints,
		Timestamps: summary.Timestamps,
	})

	media.CleanupTempFile(job.MediaURL)

	s.SSEHub.CleanupOld(job.SummaryID, 5*time.Minute)

	return nil
}
