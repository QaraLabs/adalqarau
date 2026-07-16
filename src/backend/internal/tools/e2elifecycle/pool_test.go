package e2elifecycle

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestOpenDirectPoolDisabled(t *testing.T) {
	pool, err := OpenDirectPool(context.Background(), config.E2ELifecycleDatabaseSettings{})
	if err != nil || pool != nil {
		t.Fatalf("OpenDirectPool() = %v, %v", pool, err)
	}
}

func TestOpenDirectPoolRejectsPgBouncer(t *testing.T) {
	dsn := os.Getenv("E2E_SECURITY_PGBOUNCER_URL")
	if dsn == "" {
		t.Skip("E2E_SECURITY_PGBOUNCER_URL is not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	pool, err := OpenDirectPool(ctx, config.E2ELifecycleDatabaseSettings{
		DSN: dsn, MaxConns: 4,
	})
	if pool != nil {
		pool.Close()
	}
	if err == nil {
		t.Fatal("OpenDirectPool() accepted PgBouncer")
	}
}

func TestDedicatedLifecyclePoolWorksWhenApplicationPoolIsSaturated(t *testing.T) {
	dsn := os.Getenv("E2E_SECURITY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("E2E_SECURITY_TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	appConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse application pool: %v", err)
	}
	appConfig.MaxConns = 2
	appPool, err := pgxpool.NewWithConfig(ctx, appConfig)
	if err != nil {
		t.Fatalf("open application pool: %v", err)
	}
	defer appPool.Close()
	lifecyclePool, err := OpenDirectPool(ctx, config.E2ELifecycleDatabaseSettings{
		DSN: dsn, MaxConns: 4,
	})
	if err != nil {
		t.Fatalf("open lifecycle pool: %v", err)
	}
	defer lifecyclePool.Close()

	principalID, runID := createLifecycleFixture(t, ctx, lifecyclePool)
	t.Cleanup(func() { cleanupLifecycleFixture(lifecyclePool, principalID) })
	first, err := appPool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire first application connection: %v", err)
	}
	defer first.Release()
	second, err := appPool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire second application connection: %v", err)
	}
	defer second.Release()

	manager := NewManager(lifecyclePool, func(conn *pgxpool.Conn) Queries {
		return db.New(conn)
	})
	release, err := manager.Acquire(ctx, int32(principalID), runID.String(), "pool-saturation-test")
	if err != nil {
		t.Fatalf("Acquire() with saturated application pool error = %v", err)
	}
	if err = release(); err != nil {
		t.Fatalf("release lifecycle lease: %v", err)
	}
}

func createLifecycleFixture(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) (int, uuid.UUID) {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin lifecycle fixture: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	username := "e2e.pool." + strings.ReplaceAll(uuid.NewString(), "-", "")
	var principalID int
	if err = tx.QueryRow(ctx, `
		INSERT INTO users (username, provider, google_sub, google_email)
		VALUES ($1, 'e2e', NULL, NULL) RETURNING id`, username).Scan(&principalID); err != nil {
		t.Fatalf("insert lifecycle principal: %v", err)
	}
	if _, err = tx.Exec(ctx, `
		INSERT INTO e2e_test_credentials (app_user_id, authula_user_id, password_hash, enabled)
		VALUES ($1, $2, 'integration-only-hash', TRUE)`, principalID, "pool-"+uuid.NewString()); err != nil {
		t.Fatalf("insert lifecycle credential: %v", err)
	}
	runID := uuid.New()
	if _, err = tx.Exec(ctx, `
		INSERT INTO e2e_test_runs (run_id, app_user_id, expires_at)
		VALUES ($1, $2, clock_timestamp() + interval '10 minutes')`, runID, principalID); err != nil {
		t.Fatalf("insert lifecycle run: %v", err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatalf("commit lifecycle fixture: %v", err)
	}
	return principalID, runID
}

func cleanupLifecycleFixture(pool *pgxpool.Pool, principalID int) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := pool.Begin(ctx)
	if err != nil {
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, _ = tx.Exec(ctx, `DELETE FROM e2e_test_run_leases WHERE app_user_id = $1`, principalID)
	_, _ = tx.Exec(ctx, `DELETE FROM e2e_test_runs WHERE app_user_id = $1`, principalID)
	_, _ = tx.Exec(ctx, `DELETE FROM e2e_test_credentials WHERE app_user_id = $1`, principalID)
	_, _ = tx.Exec(ctx, `DELETE FROM users WHERE id = $1`, principalID)
	_ = tx.Commit(ctx)
}
