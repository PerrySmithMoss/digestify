package service

import (
	"context"
	"encoding/json"
	"errors"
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
	summarizer summarisers.Summariser,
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
		Summariser:     summarizer,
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

func (s *SummaryService) HandleSummaryJob(ctx context.Context, job SummaryJob) error {
	jobCtx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()

	var mediaPath, jobTmpDir string
	var cleanup bool

	if strings.HasPrefix(job.MediaURL, "https://www.youtube.com") || strings.HasPrefix(job.MediaURL, "https://youtu.be") {
		tmpFile, tmpDir, err := media.DownloadYouTube(job.MediaURL)
		if err != nil {
			log.Printf("[Job %s] Failed to download YouTube video: %v", job.SummaryID, err)
			return s.Repo.FailSummary(jobCtx, job.SummaryID, "Failed to download media")
		}
		mediaPath = tmpFile
		jobTmpDir = tmpDir
		cleanup = true
	} else {
		mediaPath = job.MediaURL
		cleanup = false
	}

	// Cleanup temp folders
	defer func() {
		if cleanup {
			log.Printf("[Job %s] Cleaning up temp folder: %s", job.SummaryID, jobTmpDir)
			if err := media.CleanupTempDir(jobTmpDir); err != nil {
				log.Printf("[Job %s] Failed to clean temp folder: %v", job.SummaryID, err)
			} else {
				log.Printf("[Job %s] Temp folder cleaned", job.SummaryID)
			}
		}
	}()

	log.Printf("[Job %s] mediaPath: %s", job.SummaryID, mediaPath)

	// --- Step 1: Inspect media ---
	duration, err := s.MediaInspector.GetDuration(jobCtx, mediaPath)
	if err != nil {
		log.Printf("[Job %s] Failed to inspect media: %v", job.SummaryID, err)
		return s.Repo.FailSummary(jobCtx, job.SummaryID, "Failed to inspect media duration")
	}
	log.Printf("[Job %s] duration %s", job.SummaryID, duration)

	// Limit free users
	if job.UserID == nil && duration > 10*time.Minute {
		return s.Repo.FailSummary(jobCtx, job.SummaryID, "Only paid users can summarise videos longer than 10 minutes")
	}

	s.PublishProgress(jobCtx, job.SummaryID, 10, "", nil, nil)

	// --- Step 2: Transcription ---
	transcript, err := s.Transcriber.Transcribe(jobCtx, mediaPath)
	if err != nil {
		log.Printf("[Job %s] Transcription failed: %v", job.SummaryID, err)
		return s.Repo.FailSummary(jobCtx, job.SummaryID, "Failed to transcribe media")
	}
	s.PublishProgress(jobCtx, job.SummaryID, 40, "", nil, nil)

	// --- Step 3: Summarisation ---
	summary, err := s.Summariser.Generate(jobCtx, transcript)
	if err != nil {
		log.Printf("[Job %s] Summarisation failed: %v", job.SummaryID, err)
		return s.Repo.FailSummary(jobCtx, job.SummaryID, "Failed to summarise transcript")
	}
	s.PublishProgress(jobCtx, job.SummaryID, 80, "", nil, nil)

	// --- Step 4: Save summary ---
	if err := s.Repo.CompleteSummary(jobCtx, job.SummaryID, summary.SummaryText,
		map[string]interface{}{"points": summary.KeyPoints},
		map[string]interface{}{"timestamps": summary.Timestamps}); err != nil {
		log.Printf("[Job %s] Failed to save summary: %v", job.SummaryID, err)
		return err
	}

	s.PublishProgress(jobCtx, job.SummaryID, 100, summary.SummaryText, summary.KeyPoints, summary.Timestamps)
	log.Printf("[Job %s] Summary job completed successfully", job.SummaryID)
	return nil
}
