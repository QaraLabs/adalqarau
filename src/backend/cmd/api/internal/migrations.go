package internal

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"

	"github.com/pressly/goose/v3"
)

func RunMigrations(ctx context.Context, dsn string) error {
	const op = "internal.RunMigrations"

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		logger.Error(
			ctx,
			"Failed to open database connection for migrations",
			"op",
			op,
			logger.WithError(err),
		)
		return fmt.Errorf("%s: open database connection: %w", op, err)
	}
	defer db.Close()

	migrationsDir := os.Getenv("MIGRATION_PATH")
	if migrationsDir == "" {
		migrationsDir = "./migrations"
	}

	if err = goose.Up(db, migrationsDir); err != nil {
		logger.Error(ctx, "Failed to run migrations", "op", op, logger.WithError(err))
		return fmt.Errorf("%s: apply migrations: %w", op, err)
	}

	logger.Info(ctx, "Database migrations applied successfully", "op", op)
	return nil
}
