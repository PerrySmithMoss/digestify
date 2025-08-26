package http

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/PerrySmithMoss/digestify/internal/summary/service"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/media"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/sse"
	"github.com/google/uuid"
)

type Handler struct {
	SummaryService *service.SummaryService
	MediaInspector media.MediaInspector
	SSEHub         *sse.SSEHub
}

func NewHandler(
	svc *service.SummaryService,
	inspector media.MediaInspector,
	hub *sse.SSEHub,
) *Handler {
	return &Handler{
		SummaryService: svc,
		MediaInspector: inspector,
		SSEHub:         hub,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(r.URL.Path, "/")

	switch r.Method {
	case http.MethodGet:
		if path == "" {
			http.Error(w, "missing summary ID", http.StatusBadRequest)
			return
		}
		h.handleGetSummary(w, r, path)
	case http.MethodPost:
		h.handleCreateSummary(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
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

type CreateSummaryRequest struct {
	MediaURL    string `json:"media_url"`              // URL of the video/audio
	SummaryType string `json:"summary_type,omitempty"` // "brief", "detailed", etc.
	ContentType string `json:"content_type,omitempty"` // "video", "audio", "podcast"
}

func (h *Handler) handleCreateSummary(w http.ResponseWriter, r *http.Request) {
	var req CreateSummaryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.MediaURL == "" {
		http.Error(w, "media_url is required", http.StatusBadRequest)
		return
	}

	if req.SummaryType == "" {
		req.SummaryType = "brief" // default summary type
	}

	ctx := r.Context()

	// TODO: add auth
	// userID := getUserIDFromContext(ctx)
	var userID *uuid.UUID = nil // guest users for now

	// validate duration for free users
	duration, err := h.MediaInspector.GetDuration(ctx, req.MediaURL)
	if err != nil {
		http.Error(w, "failed to inspect media", http.StatusInternalServerError)
		return
	}

	maxFreeDuration := 20 * time.Minute // free tier limit
	if userID == nil && duration > maxFreeDuration {
		http.Error(w, "Only paid users can summarise videos longer than 10 minutes", http.StatusForbidden)
		return
	}

	contentItemID, err := h.SummaryService.Repo.GetOrCreateContentItem(
		ctx,
		req.MediaURL,
		userID,
		req.ContentType, // "video" | "audio" etc.
	)
	if err != nil {
		http.Error(w, "failed to get or create content item", http.StatusInternalServerError)
		return
	}

	// create pending summary
	summaryID, err := h.SummaryService.Repo.CreateSummary(
		ctx,
		contentItemID,
		userID,
		req.SummaryType,
	)
	if err != nil {
		http.Error(w, "failed to create summary", http.StatusInternalServerError)
		return
	}

	err = h.SummaryService.EnqueueSummaryJob(ctx, summaryID, req.MediaURL)
	if err != nil {
		http.Error(w, "failed to enqueue summary job", http.StatusInternalServerError)
		return
	}

	resp := map[string]string{"id": summaryID.String()}

	w.WriteHeader(http.StatusAccepted)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// SSEHandler streams summary job progress for a given summaryID
// TODO: move SSEHub to Redis Pub/Sub pattern if scaling to multi-instance
func (h *Handler) SummaryProgressSSE(w http.ResponseWriter, r *http.Request) {
	summaryIDStr := r.URL.Query().Get("summary_id")
	if summaryIDStr == "" {
		http.Error(w, "summary_id is required", http.StatusBadRequest)
		return
	}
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

	ch := h.SSEHub.Subscribe(summaryID)
	defer h.SSEHub.Unsubscribe(summaryID, ch)

	ctx := r.Context()

	for {
		select {
		case <-ctx.Done():
			return // client closed connection
		case event, ok := <-ch:
			if !ok {
				return
			}

			data, err := json.Marshal(event)
			if err != nil {
				log.Println("SSE marshal error:", err)
				return
			}

			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}
