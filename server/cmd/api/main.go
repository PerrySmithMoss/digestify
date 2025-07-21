package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/rs/cors"

	"github.com/PerrySmithMoss/digestify/internal/config"
	"github.com/PerrySmithMoss/digestify/internal/db"
	"github.com/PerrySmithMoss/digestify/internal/store"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file")
	}

	cfg := config.Load()

	// init db
	postgresqlDbAddr := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=%s",
		cfg.DB.DBUser, cfg.DB.DBPassword, cfg.DB.DBHost, cfg.DB.DBName, cfg.DB.DBSslMode)

	db, err := db.New(
		postgresqlDbAddr,
		cfg.DB.DBMaxOpenConnections,
		cfg.DB.DBMaxIdleConnections,
		cfg.DB.DBMaxIdleTime,
	)
	if err != nil {
		log.Panic(err)
	}

	defer db.Close()
	log.Printf("DB connection established 👍")

	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   cfg.Cors.AllowedOrigins,
		AllowedMethods:   cfg.Cors.AllowedMethods,
		AllowedHeaders:   cfg.Cors.AllowedHeaders,
		AllowCredentials: cfg.Cors.AllowCredentials,
	})

	store := store.NewStorage(db)

	app := &application{
		cfg:   cfg,
		store: store,
		cors:  corsHandler,
	}
	hdl := app.mount()

	log.Fatal(app.run(hdl))
}
