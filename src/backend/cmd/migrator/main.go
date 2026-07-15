package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/migrations"
)

func main() {
	ctx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	if err := run(ctx); err != nil {
		stopSignals()
		_, _ = fmt.Fprintf(os.Stderr, "adalqarau-migrator: %v\n", err)
		os.Exit(1)
	}
	stopSignals()
}

func run(ctx context.Context) error {
	cfg := config.Config{
		Database: config.ConfigDatabase{
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
		},
	}
	cfg.Database.DbName = os.Getenv("DB_NAME")
	cfg.Database.Host = os.Getenv("DB_HOST")
	cfg.Database.Port = os.Getenv("DB_PORT")
	if cfg.Database.Host == "" || cfg.Database.Port == "" || cfg.Database.DbName == "" || cfg.Database.User == "" {
		return fmt.Errorf("database settings DB_USER, DB_NAME, DB_HOST, and DB_PORT are required")
	}

	migrationConfig, err := migrations.ConfigFromEnv(config.DatabaseDSN(cfg))
	if err != nil {
		return err
	}
	runErr := migrations.Run(ctx, migrationConfig)
	if runErr != nil {
		return runErr
	}
	return nil
}
