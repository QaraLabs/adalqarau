package internal

import (
	"context"
	"database/sql"
	"os"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"

	"github.com/pressly/goose/v3"
)

func RunMigrations(ctx context.Context, dsn string) {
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
		return
	}
	defer db.Close()

	migrationsDir := os.Getenv("MIGRATION_PATH")
	if migrationsDir == "" {
		migrationsDir = "./migrations"
	}

	if err = goose.Up(db, migrationsDir); err != nil {
		logger.Error(ctx, "Failed to run migrations", "op", op, logger.WithError(err))
		return
	}

	logger.Info(ctx, "Database migrations applied successfully", "op", op)
}
