package main

import (
	"context"
	"flag"
	"log"
	"time"

	"github.com/PerrySmithMoss/digestify/internal/config"
	"github.com/PerrySmithMoss/digestify/internal/db"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found — continuing without it")
	}

	action := flag.String("action", "up", "Migration action (up, down, reset, status, to)")
	version := flag.Int64("version", 0, "Version to migrate to (only for 'to' action)")
	name := flag.String("name", "", "Name for the new migration (only for 'create' action)")
	migrationType := flag.String("type", "sql", "Type of migration to create (sql or go)")

	flag.Parse()

	if *action == "create" && *name == "" {
		log.Fatal("You must specify a --name for the 'create' action")
	}

	var mType goose.MigrationType
	switch *migrationType {
	case "sql":
		mType = goose.TypeSQL
	case "go":
		mType = goose.TypeGo
	default:
		log.Fatalf("Invalid migration type: %s. Must be 'sql' or 'go'.", *migrationType)
	}

	cfg := config.Load()

	dbUrl := cfg.DB.DSN()

	migrationService, err := db.NewMigrationService(dbUrl)
	if err != nil {
		log.Fatalf("Failed to initialize migration service: %v", err)
	}
	defer migrationService.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	switch *action {
	case "create":
		err = migrationService.RunGooseCreate(ctx, *name, mType)
	case "up":
		err = migrationService.MigrateUp(ctx)
	case "down":
		err = migrationService.MigrateDown(ctx)
	case "reset":
		err = migrationService.Reset(ctx)
	case "status":
		err = migrationService.Status(ctx)
	case "to":
		if *version == 0 {
			log.Fatal("You must specify a version with --version for the 'to' action")
		}
		err = migrationService.MigrateTo(ctx, *version)
	default:
		log.Fatalf("Unknown action: %s", *action)
	}

	if err != nil {
		log.Fatalf("Migration action failed: %v", err)
	}

	log.Printf("Migration action '%s' completed successfully", *action)
}
