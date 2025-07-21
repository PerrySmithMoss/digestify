package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/PerrySmithMoss/digestify/internal/config"
	"github.com/PerrySmithMoss/digestify/internal/store"
	"github.com/rs/cors"
)

type application struct {
	cfg   *config.Config
	store store.Storage
	cors  *cors.Cors
}

func (app *application) mount() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	return app.cors.Handler(mux)
}

func (app *application) run(hdl http.Handler) error {
	appAddr := fmt.Sprintf(":%s", app.cfg.App.AppPort)

	srv := &http.Server{
		Addr:         appAddr,
		Handler:      hdl,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 15,
		IdleTimeout:  time.Minute,
	}

	log.Printf("Server listening on %s:%s\n", app.cfg.App.AppHost, app.cfg.App.AppPort)

	return srv.ListenAndServe()
}
