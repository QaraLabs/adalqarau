package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

const integrationIndicator = 1

func TestE2ESecurityMigrationRecoveryAndOwnership(t *testing.T) {
	dsn := os.Getenv("E2E_SECURITY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("E2E_SECURITY_TEST_DATABASE_URL is not set")
	}
	database, openErr := sql.Open("pgx", dsn)
	if openErr != nil {
		t.Fatalf("open integration database: %v", openErr)
	}
	t.Cleanup(func() { _ = database.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	if pingErr := database.PingContext(ctx); pingErr != nil {
		t.Fatalf("ping integration database: %v", pingErr)
	}

	principalID := createIntegrationPrincipal(t, ctx, database)
	runID := uuid.New()
	createIntegrationRun(t, ctx, database, runID, principalID)
	indicatorIDs := []int64{
		time.Now().UnixNano(),
		time.Now().UnixNano() + 1,
		time.Now().UnixNano() + 2,
	}
	t.Cleanup(func() {
		cleanupIntegrationRows(database, principalID, indicatorIDs)
	})

	t.Run("nullable baseline restores the complete pre-image", func(t *testing.T) {
		indicatorID := indicatorIDs[0]
		insertIntegrationIndicator(t, ctx, database, indicatorID)
		mutateIntegrationIndicator(t, ctx, database, runID, principalID, indicatorID, 2, "e2e", "e2e")
		rollbackIntegrationIndicator(t, ctx, database, runID, indicatorID)
		assertIndicatorState(t, ctx, database, indicatorID, 1, "", "")
		assertOwnedIndicatorResidue(t, ctx, database, runID, indicatorID, 0, 0)
	})

	t.Run("ordinary per-field writes after E2E are preserved", func(t *testing.T) {
		indicatorID := indicatorIDs[1]
		insertIntegrationIndicator(t, ctx, database, indicatorID)
		insertIntegrationEvent(t, ctx, database, indicatorID, 1, "ordinary-before", uuid.Nil, 0)
		mutateIntegrationIndicator(t, ctx, database, runID, principalID, indicatorID, 2, "e2e", "e2e")
		if _, err := database.ExecContext(ctx, `
			UPDATE indicators.accelerated_payments
			SET reason = 'ordinary-after'
			WHERE id = $1`, indicatorID); err != nil {
			t.Fatalf("write ordinary post-E2E field: %v", err)
		}
		insertIntegrationEvent(t, ctx, database, indicatorID, 2, "ordinary-after", uuid.Nil, 0)
		rollbackIntegrationIndicator(t, ctx, database, runID, indicatorID)
		assertIndicatorState(t, ctx, database, indicatorID, 1, "", "ordinary-after")
		assertOwnedIndicatorResidue(t, ctx, database, runID, indicatorID, 0, 0)
	})

	t.Run("ordinary writer blocks a later E2E mutation", func(t *testing.T) {
		indicatorID := indicatorIDs[2]
		insertIntegrationIndicator(t, ctx, database, indicatorID)
		mutateIntegrationIndicator(t, ctx, database, runID, principalID, indicatorID, 2, "e2e", "e2e")
		insertIntegrationEvent(t, ctx, database, indicatorID, 2, "ordinary-between", uuid.Nil, 0)
		tx, txErr := database.BeginTx(ctx, nil)
		if txErr != nil {
			t.Fatalf("begin second E2E mutation: %v", txErr)
		}
		_, txErr = tx.ExecContext(ctx, `SELECT e2e_begin_indicator_mutation($1, $2)`, runID, integrationIndicator)
		if txErr == nil {
			_, txErr = tx.ExecContext(ctx, `
				UPDATE indicators.accelerated_payments
				SET status = 3, assigned_to = 'e2e-again', reason = 'e2e-again'
				WHERE id = $1`, indicatorID)
		}
		_ = tx.Rollback()
		if txErr == nil || !strings.Contains(txErr.Error(), "ownership changed") {
			t.Fatalf("second E2E mutation error = %v, want ownership rejection", txErr)
		}
		rollbackIntegrationIndicator(t, ctx, database, runID, indicatorID)
	})

	t.Run("legacy E2E event after an ordinary writer fails closed", func(t *testing.T) {
		indicatorID := indicatorIDs[2]
		if _, err := database.ExecContext(ctx, `DELETE FROM indicator_events WHERE indicator = $1 AND indicator_id = $2`, integrationIndicator, indicatorID); err != nil {
			t.Fatalf("reset event fixture: %v", err)
		}
		if _, err := database.ExecContext(ctx, `UPDATE indicators.accelerated_payments SET status = 1, assigned_to = NULL, reason = NULL WHERE id = $1`, indicatorID); err != nil {
			t.Fatalf("reset indicator fixture: %v", err)
		}
		mutateIntegrationIndicator(t, ctx, database, runID, principalID, indicatorID, 2, "e2e", "e2e")
		insertIntegrationEvent(t, ctx, database, indicatorID, 2, "ordinary-between", uuid.Nil, 0)
		insertIntegrationEvent(t, ctx, database, indicatorID, 3, "legacy-e2e", runID, principalID)
		_, err := database.ExecContext(ctx, `SELECT rollback_e2e_indicator_entity($1, 'indicators.accelerated_payments'::regclass, $2)`, runID, indicatorID)
		if err == nil || !strings.Contains(err.Error(), "follows an ordinary writer") {
			t.Fatalf("legacy interleaving rollback error = %v, want fail-closed rejection", err)
		}
		assertOwnedIndicatorResidue(t, ctx, database, runID, indicatorID, 1, 2)
	})

	t.Run("suite ownership rejects a live peer and recovers only an expired owner", func(t *testing.T) {
		var abandoned []byte
		if err := database.QueryRowContext(ctx, `SELECT claim_e2e_test_suite_owner($1, $2, interval '90 seconds')`, runID, principalID).Scan(&abandoned); err != nil {
			t.Fatalf("claim initial owner: %v", err)
		}
		secondRunID := uuid.New()
		if _, err := database.ExecContext(ctx, `SELECT claim_e2e_test_suite_owner($1, $2, interval '90 seconds')`, secondRunID, principalID); err == nil {
			t.Fatal("live suite owner allowed a second owner")
		}
		if _, err := database.ExecContext(ctx, `
			UPDATE e2e_test_suite_owner
			SET heartbeat_at = clock_timestamp() - interval '2 minutes',
				expires_at = clock_timestamp() - interval '1 second'`); err != nil {
			t.Fatalf("expire suite owner: %v", err)
		}
		var recovered string
		if err := database.QueryRowContext(ctx, `SELECT unnest(claim_e2e_test_suite_owner($1, $2, interval '90 seconds'))::text`, secondRunID, principalID).Scan(&recovered); err != nil {
			t.Fatalf("claim after owner expiry: %v", err)
		}
		if recovered != runID.String() {
			t.Fatalf("recoverable run = %q, want %q", recovered, runID)
		}
		if _, err := database.ExecContext(ctx, `SELECT release_e2e_test_suite_owner($1, $2)`, secondRunID, principalID); err != nil {
			t.Fatalf("release suite owner: %v", err)
		}
	})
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
		INSERT INTO e2e_test_credentials (app_user_id, authula_user_id, password_hash, enabled)
		VALUES ($1, $2, 'integration-only-hash', TRUE)`, principalID, "e2e-"+uuid.NewString()); err != nil {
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

func insertIntegrationIndicator(t *testing.T, ctx context.Context, database *sql.DB, indicatorID int64) {
	t.Helper()
	if _, err := database.ExecContext(ctx, `
		INSERT INTO indicators.accelerated_payments (id, contract_number_sys, status)
		VALUES ($1, $2, 1)`, indicatorID, fmt.Sprintf("integration-%d", indicatorID)); err != nil {
		t.Fatalf("insert indicator fixture: %v", err)
	}
}

func mutateIntegrationIndicator(t *testing.T, ctx context.Context, database *sql.DB, runID uuid.UUID, principalID int, indicatorID int64, status int, assignedTo, reason string) {
	t.Helper()
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin E2E mutation: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `SELECT e2e_begin_indicator_mutation($1, $2)`, runID, integrationIndicator); err != nil {
		t.Fatalf("begin E2E mutation context: %v", err)
	}
	if _, err = tx.ExecContext(ctx, `
		UPDATE indicators.accelerated_payments
		SET status = $2, assigned_to = $3, reason = $4
		WHERE id = $1`, indicatorID, status, assignedTo, reason); err != nil {
		t.Fatalf("update E2E indicator: %v", err)
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO indicator_events (
			indicator, indicator_id, status, login, reason, e2e_run_id, e2e_actor_id
		) VALUES ($1, $2, $3, 'e2e.integration', $4, $5, $6)`, integrationIndicator, indicatorID, status, reason, runID, principalID); err != nil {
		t.Fatalf("insert E2E event: %v", err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatalf("commit E2E mutation: %v", err)
	}
}

func insertIntegrationEvent(t *testing.T, ctx context.Context, database *sql.DB, indicatorID int64, status int, login string, runID uuid.UUID, principalID int) {
	t.Helper()
	var provenanceRun any
	var provenanceActor any
	if runID != uuid.Nil {
		provenanceRun = runID
		provenanceActor = principalID
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO indicator_events (
			indicator, indicator_id, status, login, e2e_run_id, e2e_actor_id
		) VALUES ($1, $2, $3, $4, $5, $6)`, integrationIndicator, indicatorID, status, login, provenanceRun, provenanceActor); err != nil {
		t.Fatalf("insert integration event: %v", err)
	}
}

func rollbackIntegrationIndicator(t *testing.T, ctx context.Context, database *sql.DB, runID uuid.UUID, indicatorID int64) {
	t.Helper()
	if _, err := database.ExecContext(ctx, `SELECT rollback_e2e_indicator_entity($1, 'indicators.accelerated_payments'::regclass, $2)`, runID, indicatorID); err != nil {
		t.Fatalf("rollback indicator: %v", err)
	}
}

func assertIndicatorState(t *testing.T, ctx context.Context, database *sql.DB, indicatorID int64, wantStatus int, wantAssignedTo, wantReason string) {
	t.Helper()
	var status int
	var assignedTo, reason sql.NullString
	if err := database.QueryRowContext(ctx, `SELECT status, assigned_to, reason FROM indicators.accelerated_payments WHERE id = $1`, indicatorID).Scan(&status, &assignedTo, &reason); err != nil {
		t.Fatalf("read indicator state: %v", err)
	}
	if status != wantStatus || assignedTo.String != wantAssignedTo || reason.String != wantReason {
		t.Fatalf("indicator state = (%d, %q, %q), want (%d, %q, %q)", status, assignedTo.String, reason.String, wantStatus, wantAssignedTo, wantReason)
	}
}

func assertOwnedIndicatorResidue(t *testing.T, ctx context.Context, database *sql.DB, runID uuid.UUID, indicatorID int64, wantJournal, wantEvents int) {
	t.Helper()
	var journal, events int
	if err := database.QueryRowContext(ctx, `
		SELECT
			(SELECT count(*) FROM e2e_indicator_rollback_journal WHERE run_id = $1 AND entity_id = $2),
			(SELECT count(*) FROM indicator_events WHERE e2e_run_id = $1 AND indicator_id = $2)`, runID, indicatorID).Scan(&journal, &events); err != nil {
		t.Fatalf("read indicator residue: %v", err)
	}
	if journal != wantJournal || events != wantEvents {
		t.Fatalf("owned residue = (%d, %d), want (%d, %d)", journal, events, wantJournal, wantEvents)
	}
}

func cleanupIntegrationRows(database *sql.DB, principalID int, indicatorIDs []int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return
	}
	defer func() { _ = tx.Rollback() }()
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_test_suite_owner WHERE app_user_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM indicator_events WHERE indicator_id = ANY($1)`, indicatorIDs)
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_indicator_rollback_journal WHERE entity_id = ANY($1)`, indicatorIDs)
	_, _ = tx.ExecContext(ctx, `DELETE FROM indicators.accelerated_payments WHERE id = ANY($1)`, indicatorIDs)
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_test_sessions WHERE app_user_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_test_run_leases WHERE app_user_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_test_objects WHERE e2e_actor_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_company_reports WHERE e2e_actor_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_test_runs WHERE app_user_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM e2e_test_credentials WHERE app_user_id = $1`, principalID)
	_, _ = tx.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, principalID)
	_ = tx.Commit()
}
