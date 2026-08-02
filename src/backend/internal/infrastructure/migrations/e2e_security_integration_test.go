package migrations

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestE2ESecurityMigrationSuiteOwnership(t *testing.T) {
	dsn := os.Getenv("E2E_SECURITY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("E2E_SECURITY_TEST_DATABASE_URL is not set")
	}
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open integration database: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	if err = database.PingContext(ctx); err != nil {
		t.Fatalf("ping integration database: %v", err)
	}

	principalID := createIntegrationPrincipal(t, ctx, database)
	runID := uuid.New()
	createIntegrationRun(t, ctx, database, runID, principalID)
	t.Cleanup(func() { cleanupIntegrationRows(database, principalID) })

	var abandoned []byte
	if err = database.QueryRowContext(ctx, `SELECT claim_e2e_test_suite_owner($1, $2, interval '90 seconds')`, runID, principalID).Scan(&abandoned); err != nil {
		t.Fatalf("claim initial owner: %v", err)
	}
	secondRunID := uuid.New()
	if _, err = database.ExecContext(ctx, `SELECT claim_e2e_test_suite_owner($1, $2, interval '90 seconds')`, secondRunID, principalID); err == nil {
		t.Fatal("live suite owner allowed a second owner")
	}
	if _, err = database.ExecContext(ctx, `
		UPDATE e2e_test_suite_owner
		SET heartbeat_at = clock_timestamp() - interval '2 minutes',
			expires_at = clock_timestamp() - interval '1 second'`); err != nil {
		t.Fatalf("expire suite owner: %v", err)
	}
	var recovered string
	if err = database.QueryRowContext(ctx, `SELECT unnest(claim_e2e_test_suite_owner($1, $2, interval '90 seconds'))::text`, secondRunID, principalID).Scan(&recovered); err != nil {
		t.Fatalf("claim after owner expiry: %v", err)
	}
	if recovered != runID.String() {
		t.Fatalf("recoverable run = %q, want %q", recovered, runID)
	}
	if _, err = database.ExecContext(ctx, `SELECT release_e2e_test_suite_owner($1, $2)`, secondRunID, principalID); err != nil {
		t.Fatalf("release suite owner: %v", err)
	}
}

func createIntegrationPrincipal(t *testing.T, ctx context.Context, database *sql.DB) int {
	t.Helper()
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin principal fixture: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	username := "e2e.integration." + strings.ReplaceAll(uuid.NewString(), "-", "")
	var principalID int
	if err = tx.QueryRowContext(ctx, `
		INSERT INTO users (username, provider, google_sub, google_email)
		VALUES ($1, 'e2e', NULL, NULL) RETURNING id`, username).Scan(&principalID); err != nil {
		t.Fatalf("insert principal fixture: %v", err)
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO e2e_test_credentials (app_user_id, authula_user_id, enabled)
		VALUES ($1, $2, TRUE)`, principalID, "e2e-"+uuid.NewString()); err != nil {
		t.Fatalf("insert credential fixture: %v", err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatalf("commit principal fixture: %v", err)
	}
	return principalID
}

func createIntegrationRun(t *testing.T, ctx context.Context, database *sql.DB, runID uuid.UUID, principalID int) {
	t.Helper()
	if _, err := database.ExecContext(ctx, `
		INSERT INTO e2e_test_runs (run_id, app_user_id, expires_at)
		VALUES ($1, $2, clock_timestamp() + interval '10 minutes')`, runID, principalID); err != nil {
		t.Fatalf("insert run fixture: %v", err)
	}
}

func cleanupIntegrationRows(database *sql.DB, principalID int) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return
	}
	defer func() { _ = tx.Rollback() }()
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_test_suite_owner WHERE app_user_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_test_sessions WHERE app_user_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_test_run_leases WHERE app_user_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_test_objects WHERE e2e_actor_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_company_reports WHERE e2e_actor_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_test_runs WHERE app_user_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_test_credentials WHERE app_user_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, principalID)
	_ = tx.Commit()
}
