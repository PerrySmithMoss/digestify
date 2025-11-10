package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/PerrySmithMoss/digestify/internal/cache/redis"
	"github.com/PerrySmithMoss/digestify/internal/config"
	"github.com/PerrySmithMoss/digestify/internal/db"
	"github.com/PerrySmithMoss/digestify/internal/store"
	"github.com/PerrySmithMoss/digestify/internal/summary/service"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/media"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/summarisers"
	"github.com/PerrySmithMoss/digestify/internal/summary/service/transcribers"
	"github.com/PerrySmithMoss/digestify/pkg/mqhelpers"
	"github.com/joho/godotenv"
	"github.com/rabbitmq/amqp091-go"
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
	summaryRepo := store.NewSummaryStore(database)

	// --- RabbitMQ Consumer ---
	conn, err := amqp091.Dial(cfg.MQ.DSN)
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ:", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal("Failed to open channel:", err)
	}
	defer ch.Close()

	consumer := mqhelpers.NewRabbitConsumer(ch)

	inspector := media.NewGenericInspector()
	transcriber := transcribers.NewDeepgramTranscriber(cfg.Deepgram.APIKey, "base")

	summariser, err := summarisers.NewGeminiSummariser(ctx, cfg.Gemini.APIKey)
	if err != nil {
		log.Fatal("Failed to initialise Gemini Summariser:", err)
	}

	// --- Cache ---
	redisClient := redis.New(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)

	// --- Services ---
	summarySvc := service.NewSummaryService(summaryRepo, nil, transcriber, summariser, inspector, redisClient)

	// --- Consume ---
	_, err = ch.QueueDeclare("summarise-tasks", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	err = consumer.Start("summarise-tasks", func(body []byte) error {
		var job service.SummaryJob
		if err := json.Unmarshal(body, &job); err != nil {
			log.Println("Invalid job payload:", err)
			return err
		}
		log.Printf("Worker handling job: %s", job.SummaryID)
		return summarySvc.HandleSummaryJob(ctx, job)
	})
	if err != nil {
		log.Fatal("Failed to start consumer:", err)
	}

	log.Println("Worker running. Listening for tasks...")

	select {} // block forever
}
