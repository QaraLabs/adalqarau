package internal

import (
	"database/sql"
	"os"

	goose "github.com/pressly/goose/v3"
	"github.com/rs/zerolog/log"
)

func RunMigrations(dsn string) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Error().Err(err).Msg("Failed to open database connection for migrations")
		return
	}
	defer db.Close()

	migrationsDir := os.Getenv("MIGRATION_PATH")
	if migrationsDir == "" {
		migrationsDir = "./migrations"
	}

	if err = goose.Up(db, migrationsDir); err != nil {
		log.Error().Err(err).Msg("Failed to run migrations")
		return
	}

	log.Info().Msg("Database migrations applied successfully")
}
