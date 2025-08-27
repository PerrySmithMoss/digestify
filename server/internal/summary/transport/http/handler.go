package http

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/PerrySmithMoss/digestify/internal/summary/service"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/media"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/sse"
	"github.com/PerrySmithMoss/digestify/pkg/httphelpers"
	"github.com/google/uuid"
)

const MaxUploadSize = 100 << 20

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

	if file != nil {
		defer file.Close()

		var err error
		mediaURL, err = media.SaveTempFile(file, header)
		if err != nil {
			httphelpers.WriteJSONError(w, http.StatusInternalServerError, "failed to save uploaded file")
			return
		}
		/*
		 Once the worker has processed the job inside HandleSummaryJob,
		 the temp file is then cleaned up.
		*/
	}

	contentType := "url"
	if file != nil {
		contentType = "file"
	}

	contentItemID, err := h.SummaryService.Repo.GetOrCreateContentItem(ctx, mediaURL, userID, contentType)
	if err != nil {
		httphelpers.WriteJSONError(w, http.StatusInternalServerError, "failed to create content item")
		return
	}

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
