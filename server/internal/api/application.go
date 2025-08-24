package api

import (
	"github.com/PerrySmithMoss/digestify/internal/config"
	health_service "github.com/PerrySmithMoss/digestify/internal/health/service"
	"github.com/PerrySmithMoss/digestify/internal/store"
	summary_service "github.com/PerrySmithMoss/digestify/internal/summary/service"
	"github.com/rs/cors"
)

type Application struct {
	Cfg        *config.Config
	Storage    *store.Storage
	Cors       *cors.Cors
	SummarySvc *summary_service.SummaryService
	HealthSvc  *health_service.HealthService
}

func NewApplication(
	cfg *config.Config,
	storage *store.Storage,
	corsHandler *cors.Cors,
	summarySvc *summary_service.SummaryService,
	healthSvc *health_service.HealthService,
) *Application {
	return &Application{
		Cfg:        cfg,
		Storage:    storage,
		Cors:       corsHandler,
		SummarySvc: summarySvc,
		HealthSvc:  healthSvc,
	}
}
