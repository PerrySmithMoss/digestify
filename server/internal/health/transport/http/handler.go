package http

import (
	"context"
	"net/http"
	"time"

	"github.com/PerrySmithMoss/digestify/internal/health/service"
)

type Handler struct {
	Service *service.HealthService
}

func NewHandler(service *service.HealthService) *Handler {
	return &Handler{Service: service}
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.Service.Check(ctx); err != nil {
		http.Error(w, "unhealthy", http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}
