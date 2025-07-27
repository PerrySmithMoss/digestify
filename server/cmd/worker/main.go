package main

import (
	"log"

	"github.com/PerrySmithMoss/digestify/internal/config"
	"github.com/PerrySmithMoss/digestify/internal/db"
	"github.com/PerrySmithMoss/digestify/internal/mq"
	"github.com/PerrySmithMoss/digestify/internal/store"
	"github.com/PerrySmithMoss/digestify/internal/summary/service"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found — continuing without it")
	}

	cfg := config.Load()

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

	if err := mq.InitQueues(ch); err != nil {
		log.Fatal("Queue init failed:", err)
	}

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

	store := store.NewSummaryStore(database)
	summarySvc := service.NewSummaryService(store)

	deps := mq.ConsumerDependencies{
		SummaryService: summarySvc,
	}

	log.Println("Worker running. Listening for tasks...")

	if err := mq.StartAllConsumers(ch, deps); err != nil {
		log.Fatal("Failed to start consumers:", err)
	}

	select {} // block forever
}
