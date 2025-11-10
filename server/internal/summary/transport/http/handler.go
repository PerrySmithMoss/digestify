package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PerrySmithMoss/digestify/internal/cache/redis"
	"github.com/PerrySmithMoss/digestify/internal/summary/model"
	"github.com/PerrySmithMoss/digestify/internal/summary/service"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/media"
	"github.com/PerrySmithMoss/digestify/pkg/hashing"
	"github.com/PerrySmithMoss/digestify/pkg/httphelpers"
	"github.com/google/uuid"
)

const MaxUploadSize = 100 << 20

type Handler struct {
	SummaryService *service.SummaryService
	MediaInspector media.MediaInspector
	RedisClient    *redis.Client
}

func NewHandler(
	svc *service.SummaryService,
	inspector media.MediaInspector,
	redisClient *redis.Client,
) *Handler {
	return &Handler{
		SummaryService: svc,
		MediaInspector: inspector,
		RedisClient:    redisClient,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/summaries")
	path = strings.Trim(path, "/")

	parts := []string{}
	if path != "" {
		parts = strings.Split(path, "/")
	}

	switch {
	// --- POST /api/v1/summaries ---
	case r.Method == http.MethodPost && len(parts) == 0:
		h.handleCreateSummary(w, r)
		return

	// --- GET /api/v1/summaries/{id} ---
	case r.Method == http.MethodGet && len(parts) == 1:
		h.handleGetSummary(w, r, parts[0])
		return

	// --- GET /api/v1/summaries/{id}/progress ---
	case r.Method == http.MethodGet && len(parts) == 2 && parts[1] == "progress":
		h.SummaryProgressSSE(w, r, parts[0])
		return

	default:
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
}

func (h *Handler) handleGetSummary(w http.ResponseWriter, r *http.Request, id string) {
	summaryID, err := uuid.Parse(id)
	if err != nil {
		http.Error(w, "invalid summary ID", http.StatusBadRequest)
		return
	}

	summary, err := h.SummaryService.GetSummaryByID(r.Context(), summaryID)
	if err != nil {
		http.Error(w, "summary not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(summary); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

type CreateSummaryResponse struct {
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

func (h *Handler) handleCreateSummary(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if err := r.ParseMultipartForm(MaxUploadSize); err != nil {
		httphelpers.WriteJSONError(w, http.StatusBadRequest, "file size must not exceed 100MB")
		return
	}

	mediaURL := r.FormValue("media_url")

	file, header, err := r.FormFile("file")
	if err != nil && err != http.ErrMissingFile {
		httphelpers.WriteJSONError(w, http.StatusBadRequest, "failed to read file")
		return
	}

	if mediaURL == "" && file == nil {
		httphelpers.WriteJSONError(w, http.StatusBadRequest, "either file or media_url is required")
		return
	}

	summaryType := r.FormValue("summary_type")
	if summaryType == "" {
		summaryType = "brief"
	}

	// TODO: add auth
	var userID *uuid.UUID = nil // guest users for now

	// handle uploads
	if file != nil {
		defer file.Close()
		var err error
		mediaURL, err = media.SaveTempFile(file, header)
		if err != nil {
			httphelpers.WriteJSONError(w, http.StatusInternalServerError, "failed to save uploaded file")
			return
		}
	}

	source := "url"
	if file != nil {
		source = "upload"
	}

	// default content type
	contentType := "video"

	isPublic := strings.Contains(mediaURL, "youtube.com") ||
		strings.Contains(mediaURL, "youtu.be") ||
		strings.Contains(mediaURL, "vimeo.com")

	// try cache first
	if isPublic {
		cacheKey := "summary:cache:" + hashing.HashString(mediaURL)
		if cachedJSON, err := h.RedisClient.RDB.Get(ctx, cacheKey).Result(); err == nil && cachedJSON != "" {
			var cached model.Summary
			if json.Unmarshal([]byte(cachedJSON), &cached) == nil && cached.Status == "completed" {
				httphelpers.WriteJSON(w, http.StatusOK, cached)
				return
			}
		}
	}

	// check for existing summary
	contentItemID, err := h.SummaryService.Repo.GetOrCreateContentItem(ctx, mediaURL, userID, source, contentType)
	if err != nil {
		httphelpers.WriteJSONError(w, http.StatusInternalServerError, "failed to create content item")
		return
	}

	existingSummary, err := h.SummaryService.Repo.GetLatestCompletedSummary(ctx, contentItemID, summaryType)

	if err == nil && existingSummary != nil && existingSummary.Status == "completed" {
		// populate cache for public videos
		if isPublic {
			cacheKey := "summary:cache:" + hashing.HashString(mediaURL)
			if data, err := json.Marshal(existingSummary); err == nil {
				h.RedisClient.RDB.Set(ctx, cacheKey, data, 24*time.Hour)
			}
		}

		httphelpers.WriteJSON(w, http.StatusOK, existingSummary)
		return
	}

	//  no cache or existing summary, create a new one
	summaryID, err := h.SummaryService.Repo.CreateSummary(ctx, contentItemID, userID, summaryType)
	if err != nil {
		httphelpers.WriteJSONError(w, http.StatusInternalServerError, "failed to create summary")
		return
	}

	if err := h.SummaryService.EnqueueSummaryJob(ctx, summaryID, mediaURL); err != nil {
		httphelpers.WriteJSONError(w, http.StatusInternalServerError, "failed to enqueue summary job")
		return
	}

	httphelpers.WriteJSON(w, http.StatusAccepted, CreateSummaryResponse{ID: summaryID.String()})
}

func (h *Handler) SummaryProgressSSE(w http.ResponseWriter, r *http.Request, summaryIDStr string) {
	summaryID, err := uuid.Parse(summaryIDStr)
	if err != nil {
		http.Error(w, "invalid summary_id", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()

	// Send last saved progress first
	val, err := h.RedisClient.RDB.Get(ctx, "summary:"+summaryID.String()).Result()
	if err == nil {
		fmt.Fprintf(w, "data: %s\n\n", val)
		flusher.Flush()
	}

	// Subscribe to new progress events
	pubsub := h.RedisClient.SubscribeSummaryProgress(ctx, summaryID)
	defer pubsub.Close()
	ch := pubsub.Channel()

	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", msg.Payload)
			flusher.Flush()
		}
	}
}
