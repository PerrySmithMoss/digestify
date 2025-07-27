package api

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func (app *Application) Run(hdl http.Handler) error {
	appAddr := fmt.Sprintf(":%s", app.Cfg.App.AppPort)

	srv := &http.Server{
		Addr:         appAddr,
		Handler:      hdl,
		WriteTimeout: 30 * time.Second,
		ReadTimeout:  15 * time.Second,
		IdleTimeout:  time.Minute,
	}

	log.Printf("Server listening on %s:%s\n", app.Cfg.App.AppHost, app.Cfg.App.AppPort)

	return srv.ListenAndServe()
}
