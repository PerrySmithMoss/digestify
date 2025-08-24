package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/PerrySmithMoss/digestify/internal/summary/service"
	"github.com/google/uuid"
)

type Handler struct {
	SummaryService *service.SummaryService
}

func NewHandler(svc *service.SummaryService) *Handler {
	return &Handler{SummaryService: svc}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(r.URL.Path, "/") // e.g., "1234-uuid"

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

	// TODO: add auth
	// userID := getUserIDFromContext(r.Context())
	var userID *uuid.UUID = nil // guest users for now

	contentItemID, err := h.SummaryService.Repo.GetOrCreateContentItem(
		r.Context(),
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
		r.Context(),
		contentItemID,
		userID,
		req.SummaryType,
	)
	if err != nil {
		http.Error(w, "failed to create summary", http.StatusInternalServerError)
		return
	}

	err = h.SummaryService.EnqueueSummaryJob(r.Context(), summaryID, req.MediaURL)
	if err != nil {
		http.Error(w, "failed to enqueue summary job", http.StatusInternalServerError)
		return
	}

	resp := map[string]string{"id": summaryID.String()}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
