package api

import (
	"net/http"

	health_service "github.com/PerrySmithMoss/digestify/internal/health/service"
	summary_service "github.com/PerrySmithMoss/digestify/internal/summary/service"

	health_http "github.com/PerrySmithMoss/digestify/internal/health/transport/http"
	summary_http "github.com/PerrySmithMoss/digestify/internal/summary/transport/http"
)

func (app *Application) MountRoutes() http.Handler {
	mux := http.NewServeMux()

	healthSvc := health_service.NewHealthService(app.Storage)
	summarySvc := summary_service.NewSummaryService(app.Storage.SummariesRepository)

	health_http.RegisterRoutes(mux, healthSvc)
	summary_http.RegisterRoutes(mux, summarySvc)

	return app.Cors.Handler(mux)
}
