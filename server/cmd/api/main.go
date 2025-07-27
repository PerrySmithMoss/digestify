package main

import (
	"log"

	"github.com/PerrySmithMoss/digestify/internal/api"
	"github.com/PerrySmithMoss/digestify/internal/config"
	"github.com/PerrySmithMoss/digestify/internal/db"
	"github.com/PerrySmithMoss/digestify/internal/store"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found — continuing without it")
	}

	cfg := config.Load()

	database, err := db.New(
		cfg.DB.DSN(),
		cfg.DB.DBMaxOpenConnections,
		cfg.DB.DBMaxIdleConnections,
		cfg.DB.DBMaxIdleTime,
	)
	if err != nil {
		log.Fatalf("failed to initialize DB: %v", err)
	}
	defer database.Close()

	storage := store.NewStorage(database)

	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   cfg.Cors.AllowedOrigins,
		AllowedMethods:   cfg.Cors.AllowedMethods,
		AllowedHeaders:   cfg.Cors.AllowedHeaders,
		AllowCredentials: cfg.Cors.AllowCredentials,
	})

	app := api.NewApplication(cfg, storage, corsHandler)

	handler := app.MountRoutes()

	log.Printf("Starting server on %s:%v", cfg.App.AppHost, cfg.App.AppPort)
	log.Fatal(app.Run(handler))
}
