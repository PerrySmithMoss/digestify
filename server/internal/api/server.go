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

	protocol := "http"
	if app.Cfg.App.AppEnv == "production" {
		protocol = "https"
	}

	if protocol == "https" {
		log.Printf("Starting server on %s://%s", protocol, app.Cfg.App.AppHost)
	} else {
		log.Printf("Starting server on %s://%s:%v", protocol, app.Cfg.App.AppHost, app.Cfg.App.AppPort)
	}

	return srv.ListenAndServe()
}
