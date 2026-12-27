package main

import (
	"fmt"
	"os"

	"github.com/const/bikeup/internal/logging"
	"github.com/const/bikeup/internal/migrate"
)

func main() {
	logger, err := logging.Setup(logging.Options{
		Level:   getenv("LOG_LEVEL", "info"),
		Format:  getenv("LOG_FORMAT", "json"),
		Service: getenv("SERVICE_NAME", "bikeup-migrate"),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	if len(os.Args) < 2 {
		logger.Error("usage: migrate [up|down]")
		os.Exit(2)
	}
	db := os.Getenv("DATABASE_URL")
	if db == "" {
		logger.Error("DATABASE_URL is required")
		os.Exit(2)
	}
	path := os.Getenv("MIGRATIONS_PATH")
	if path == "" {
		path = "migrations"
	}
	logger.Info("running migration", "direction", os.Args[1], "path", path)
	switch os.Args[1] {
	case "up":
		err = migrate.Up(db, path)
	case "down":
		err = migrate.Down(db, path)
	default:
		logger.Error("usage: migrate [up|down]")
		os.Exit(2)
	}
	if err != nil {
		logger.Error("migration failed", "error", err)
		os.Exit(1)
	}
	logger.Info("migration complete", "direction", os.Args[1])
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
