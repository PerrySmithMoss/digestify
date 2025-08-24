package http

import (
	"net/http"

	"github.com/PerrySmithMoss/digestify/internal/summary/service"
)

func RegisterRoutes(mux *http.ServeMux, svc *service.SummaryService) {
	handler := NewHandler(svc)

	mux.Handle("/api/v1/summaries/", http.StripPrefix("/api/v1/summaries/", handler))
}
