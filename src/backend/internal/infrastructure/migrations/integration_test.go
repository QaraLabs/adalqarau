package migrations

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
)

const (
	migrationRoundTripBaseline = int64(20260715140001)
	migrationRoundTripLatest   = int64(20260716152000)
	migrationRoundTripCount    = 9
)

func TestMigrationChainRoundTripOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()

	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(); closeErr != nil {
			t.Errorf("close ephemeral PostgreSQL: %v", closeErr)
		}
	})
	if pingErr := database.PingContext(ctx); pingErr != nil {
		t.Fatalf("ping ephemeral PostgreSQL: %v", pingErr)
	}

	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		database,
		os.DirFS("../../../migrations"),
		goose.WithDisableGlobalRegistry(true),
	)
	if err != nil {
		t.Fatalf("create Goose v3.27 migration provider: %v", err)
	}

	initialResults, err := provider.Up(ctx)
	if err != nil {
		t.Fatalf("apply complete migration chain: %v", err)
	}
	if len(initialResults) <= migrationRoundTripCount {
		t.Fatalf(
			"complete migration chain applied %d migrations, want more than %d",
			len(initialResults),
			migrationRoundTripCount,
		)
	}
	assertMigrationVersion(t, ctx, provider, migrationRoundTripLatest)

	downResults, err := provider.DownTo(ctx, migrationRoundTripBaseline)
	if err != nil {
		t.Fatalf("roll back new migrations to %d: %v", migrationRoundTripBaseline, err)
	}
	if len(downResults) != migrationRoundTripCount {
		t.Fatalf(
			"rolled back %d migrations, want %d",
			len(downResults),
			migrationRoundTripCount,
		)
	}
	assertMigrationVersion(t, ctx, provider, migrationRoundTripBaseline)

	reapplyResults, err := provider.Up(ctx)
	if err != nil {
		t.Fatalf("reapply new migrations: %v", err)
	}
	if len(reapplyResults) != migrationRoundTripCount {
		t.Fatalf(
			"reapplied %d migrations, want %d",
			len(reapplyResults),
			migrationRoundTripCount,
		)
	}
	assertMigrationVersion(t, ctx, provider, migrationRoundTripLatest)
}

func assertMigrationVersion(
	t *testing.T,
	ctx context.Context,
	provider *goose.Provider,
	want int64,
) {
	t.Helper()
	got, err := provider.GetDBVersion(ctx)
	if err != nil {
		t.Fatalf("read migration version: %v", err)
	}
	if got != want {
		t.Fatalf("migration version = %d, want %d", got, want)
	}
}
