package api

import (
	"github.com/PerrySmithMoss/digestify/internal/config"
	"github.com/PerrySmithMoss/digestify/internal/store"
	"github.com/rs/cors"
)

type Application struct {
	Cfg     *config.Config
	Storage *store.Storage
	Cors    *cors.Cors
}

func NewApplication(cfg *config.Config, storage *store.Storage, corsHandler *cors.Cors) *Application {
	return &Application{
		Cfg:     cfg,
		Storage: storage,
		Cors:    corsHandler,
	}
}
