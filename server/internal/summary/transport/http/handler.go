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
	switch r.Method {
	case http.MethodGet:
		h.GetSummary(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) GetSummary(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/v1/summaries/")

	if idStr == "" {
		http.Error(w, "missing summary ID", http.StatusBadRequest)
		return
	}

	summaryID, err := uuid.Parse(idStr)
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
