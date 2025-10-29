package api

import (
	"net/http"

	health_http "github.com/PerrySmithMoss/digestify/internal/health/transport/http"
	summary_http "github.com/PerrySmithMoss/digestify/internal/summary/transport/http"
)

func (app *Application) MountRoutes() http.Handler {
	mux := http.NewServeMux()

	health_http.RegisterRoutes(mux, app.HealthSvc)
	summary_http.RegisterRoutes(mux, app.SummarySvc, app.Inspector, app.RedisClient)

	return app.Cors.Handler(mux)
}
