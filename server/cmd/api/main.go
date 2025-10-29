package main

import (
	"context"
	"log"

	"github.com/PerrySmithMoss/digestify/internal/api"
	"github.com/PerrySmithMoss/digestify/internal/cache/redis"
	"github.com/PerrySmithMoss/digestify/internal/config"
	"github.com/PerrySmithMoss/digestify/internal/db"
	health_service "github.com/PerrySmithMoss/digestify/internal/health/service"
	"github.com/PerrySmithMoss/digestify/internal/mq"
	"github.com/PerrySmithMoss/digestify/internal/store"
	summary_service "github.com/PerrySmithMoss/digestify/internal/summary/service"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/media"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/summarisers"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/transcribers"
	"github.com/PerrySmithMoss/digestify/pkg/mqhelpers"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found — continuing without it")
	}

	cfg := config.Load()
	ctx := context.Background()

	// --- Database ---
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

	// --- RabbitMQ Publisher ---
	conn, err := mq.GetConnection(cfg.MQ.DSN)
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ:", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal("Failed to open channel:", err)
	}
	defer ch.Close()

	publisher := mqhelpers.NewRabbitPublisher(ch, "summarise-tasks")

	inspector := media.NewGenericInspector()
	transcriber := transcribers.NewDeepgramTranscriber(cfg.Deepgram.APIKey, "base")

	summariser, err := summarisers.NewGeminiSummariser(ctx, cfg.Gemini.APIKey)
	if err != nil {
		log.Fatal("Failed to initialise Gemini Summariser:", err)
	}

	// --- Cache ---
	redisClient := redis.New(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)

	// --- Services ---
	summarySvc := summary_service.NewSummaryService(storage.SummariesRepository, publisher, transcriber, summariser, inspector, redisClient)
	healthSvc := health_service.NewHealthService(storage)

	// --- CORS + HTTP App ---
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   cfg.Cors.AllowedOrigins,
		AllowedMethods:   cfg.Cors.AllowedMethods,
		AllowedHeaders:   cfg.Cors.AllowedHeaders,
		AllowCredentials: cfg.Cors.AllowCredentials,
	})

	app := api.NewApplication(cfg, storage, corsHandler, summarySvc, healthSvc, inspector, redisClient)

	handler := app.MountRoutes()

	log.Fatal(app.Run(handler))
}
