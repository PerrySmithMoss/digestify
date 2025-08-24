package main

import (
	"encoding/json"
	"log"

	"github.com/PerrySmithMoss/digestify/internal/config"
	"github.com/PerrySmithMoss/digestify/internal/db"
	"github.com/PerrySmithMoss/digestify/internal/store"
	"github.com/PerrySmithMoss/digestify/internal/summary/service"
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

	// Transcriber + Summarizer strategy
	transcriber := transcribers.NewDeepgramTranscriber(cfg.Deepgram.APIKey)
	summariser := summarisers.NewChatGPTSummariser(cfg.ChatGPT.APIKey)

	// --- Services ---
	// Worker does not enqueue jobs, so Publisher = nil
	summarySvc := service.NewSummaryService(summaryRepo, nil, transcriber, summariser)

	// --- Consume ---
	err = consumer.Start("summarise-tasks", func(body []byte) error {
		var job service.SummaryJob
		if err := json.Unmarshal(body, &job); err != nil {
			log.Println("Invalid job payload:", err)
			return err
		}
		return summarySvc.HandleSummaryJob(job)
	})
	if err != nil {
		log.Fatal("Failed to start consumer:", err)
	}

	log.Println("Worker running. Listening for tasks...")

	select {} // block forever
}
