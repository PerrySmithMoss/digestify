package http

import (
	"net/http"

	"github.com/PerrySmithMoss/digestify/internal/health/service"
)

func RegisterRoutes(mux *http.ServeMux, svc *service.HealthService) {
	handler := NewHandler(svc)

	mux.HandleFunc("/health", handler.HealthCheck)
}
