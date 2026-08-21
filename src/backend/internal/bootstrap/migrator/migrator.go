package migrator

import (
	"context"
	"fmt"
	"os"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/migrations"
)

// Run loads migration configuration and applies all pending database migrations.
func Run(ctx context.Context) error {
	cfg := config.Config{
		Database: config.ConfigDatabase{
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
		},
	}
	cfg.Database.DbName = os.Getenv("DB_NAME")
	cfg.Database.Host = os.Getenv("DB_HOST")
	cfg.Database.Port = os.Getenv("DB_PORT")
	if cfg.Database.Host == "" || cfg.Database.Port == "" ||
		cfg.Database.DbName == "" || cfg.Database.User == "" {
		return fmt.Errorf("database settings DB_USER, DB_NAME, DB_HOST, and DB_PORT are required")
	}

	migrationConfig, err := migrations.ConfigFromEnv(config.DatabaseDSN(cfg))
	if err != nil {
		return fmt.Errorf("load migration configuration: %w", err)
	}
	if err = migrations.Run(ctx, migrationConfig); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}
