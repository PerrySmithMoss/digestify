package http

import (
	"net/http"

	"github.com/PerrySmithMoss/digestify/internal/cache/redis"
	"github.com/PerrySmithMoss/digestify/internal/summary/service"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/media"
)

func RegisterRoutes(mux *http.ServeMux, svc *service.SummaryService, inspector media.MediaInspector, redis *redis.Client) {
	handler := NewHandler(svc, inspector, redis)

	mux.Handle("/api/v1/summaries", handler)
	mux.Handle("/api/v1/summaries/", handler)
}
