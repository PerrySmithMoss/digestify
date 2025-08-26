package http

import (
	"net/http"

	"github.com/PerrySmithMoss/digestify/internal/summary/service"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/media"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/sse"
)

func RegisterRoutes(mux *http.ServeMux, svc *service.SummaryService, inspector media.MediaInspector, hub *sse.SSEHub) {
	handler := NewHandler(svc, inspector, hub)

	mux.Handle("/api/v1/summaries/", http.StripPrefix("/api/v1/summaries/", handler))
}
