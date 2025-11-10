package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/PerrySmithMoss/digestify/internal/cache/redis"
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

const (
	FREE_USER_MAX_DURATION = 10 * time.Minute
)

type SummaryService struct {
	Repo           store.SummariesRepository
	Publisher      mqhelpers.Publisher
	Transcriber    transcribers.Transcriber
	Summariser     summarisers.Summariser
	MediaInspector media.MediaInspector
	RedisClient    *redis.Client
}

func NewSummaryService(
	repo store.SummariesRepository,
	pub mqhelpers.Publisher,
	transcriber transcribers.Transcriber,
	summariser summarisers.Summariser,
	inspector media.MediaInspector,
	redisClient *redis.Client,
) *SummaryService {
	if pub == nil {
		pub = &mqhelpers.NoopPublisher{}
	}
	return &SummaryService{
		Repo:           repo,
		Publisher:      pub,
		Transcriber:    transcriber,
		Summariser:     summariser,
		MediaInspector: inspector,
		RedisClient:    redisClient,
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

// Publish progress to Redis
func (s *SummaryService) PublishProgress(ctx context.Context, summaryID uuid.UUID, progress int, summaryText string, keyPoints, timestamps interface{}) {
	event := map[string]interface{}{
		"progress":     progress,
		"summary_text": summaryText,
		"key_points":   keyPoints,
		"timestamps":   timestamps,
	}
	log.Printf("PublishProgress: %v", event)

	// Persist the latest progress
	data, _ := json.Marshal(event)
	if err := s.RedisClient.RDB.Set(ctx, "summary:"+summaryID.String(), data, 2*time.Hour).Err(); err != nil {
		log.Printf("failed to set summary progress in Redis: %v", err)
	}

	// Publish to subscribers
	if err := s.RedisClient.PublishSummaryProgress(ctx, summaryID, event); err != nil {
		log.Printf("failed to publish progress to Redis: %v", err)
	}
}

func (s *SummaryService) publishFailure(ctx context.Context, summaryID uuid.UUID, message string, code ...string) {
	event := map[string]interface{}{
		"status": "failed",
		"error":  message,
	}

	if len(code) > 0 {
		event["code"] = code[0]
	}

	data, _ := json.Marshal(event)

	if err := s.RedisClient.RDB.Set(ctx, "summary:"+summaryID.String(), data, 2*time.Hour).Err(); err != nil {
		log.Printf("[Job %s] Failed to set failure event in Redis: %v", summaryID, err)
	}

	if err := s.RedisClient.PublishSummaryProgress(ctx, summaryID, event); err != nil {
		log.Printf("[Job %s] Failed to publish failure event: %v", summaryID, err)
	}
}

func (s *SummaryService) failJob(ctx context.Context, summaryID uuid.UUID, message string, err error, code ...string) error {
	s.Repo.FailSummary(ctx, summaryID, message)

	s.publishFailure(ctx, summaryID, message, code...)

	if err != nil {
		return fmt.Errorf("%s: %w", message, err)
	}

	return fmt.Errorf("%s", message)
}

func (s *SummaryService) HandleSummaryJob(ctx context.Context, job SummaryJob) error {
	jobCtx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()

	var mediaPath, jobTmpDir string
	var cleanup bool

	if strings.HasPrefix(job.MediaURL, "https://www.youtube.com") || strings.HasPrefix(job.MediaURL, "https://youtu.be") {
		tmpFile, tmpDir, err := media.DownloadYouTube(job.MediaURL)
		if err != nil {
			log.Printf("[Job %s] Error downloading YouTube media: %v", job.SummaryID, err)
			return s.failJob(jobCtx, job.SummaryID, "Failed to download media", err)
		}

		mediaPath = tmpFile
		jobTmpDir = tmpDir
		cleanup = true
	} else {
		mediaPath = job.MediaURL
		cleanup = false
	}

	defer func() {
		if cleanup {
			if err := media.CleanupTempDir(jobTmpDir); err != nil {
				log.Printf("[Job %s] Failed to clean temp folder: %v", job.SummaryID, err)
			} else {
				log.Printf("[Job %s] Temp folder cleaned", job.SummaryID)
			}
		}
	}()

	duration, err := s.MediaInspector.GetDuration(jobCtx, mediaPath)
	if err != nil {
		log.Printf("[Job %s] Error inspecting media: %v", job.SummaryID, err)
		return s.failJob(jobCtx, job.SummaryID, "Failed to inspect media duration", err)
	}
	log.Printf("[Job %s] duration %s", job.SummaryID, duration)

	if job.UserID == nil && duration > FREE_USER_MAX_DURATION {
		return s.failJob(
			jobCtx,
			job.SummaryID,
			fmt.Sprintf(
				"Only paid users can summarise videos longer than %d minutes",
				int(FREE_USER_MAX_DURATION.Minutes()),
			),
			nil,
			"FREE_LIMIT_EXCEEDED",
		)
	}
	s.PublishProgress(jobCtx, job.SummaryID, 10, "", nil, nil)

	transcript, err := s.Transcriber.Transcribe(jobCtx, mediaPath)
	if err != nil {
		log.Printf("[Job %s] Error transcribing media: %v", job.SummaryID, err)
		return s.failJob(jobCtx, job.SummaryID, "Failed to transcribe media", err)
	}
	s.PublishProgress(jobCtx, job.SummaryID, 40, "", nil, nil)

	summary, err := s.Summariser.Generate(jobCtx, transcript)
	if err != nil {
		log.Printf("[Job %s] Error generating summary: %v", job.SummaryID, err)
		return s.failJob(jobCtx, job.SummaryID, "Failed to summarise transcript", err)
	}
	s.PublishProgress(jobCtx, job.SummaryID, 80, "", nil, nil)

	if err := s.Repo.CompleteSummary(jobCtx, job.SummaryID, summary.SummaryText,
		map[string]interface{}{"points": summary.KeyPoints},
		map[string]interface{}{"timestamps": summary.Timestamps}); err != nil {
		log.Printf("[Job %s] Error saving summary: %v", job.SummaryID, err)
		return s.failJob(jobCtx, job.SummaryID, "Failed to save summary", err)
	}

	s.PublishProgress(jobCtx, job.SummaryID, 100, summary.SummaryText, summary.KeyPoints, summary.Timestamps)
	return nil
}
