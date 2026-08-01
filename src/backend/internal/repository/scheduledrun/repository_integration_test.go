package scheduledrun

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestScheduledRunLifecycle(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_SCHEDULED_RUN_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_SCHEDULED_RUN_INTEGRATION_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	adminPool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer adminPool.Close()

	schema := "scheduled_run_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = adminPool.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = adminPool.Exec(context.Background(),
			"DROP SCHEMA IF EXISTS "+pgx.Identifier{schema}.Sanitize()+" CASCADE")
	})

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	poolConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, connectErr := conn.Exec(ctx, "SET search_path TO "+pgx.Identifier{schema}.Sanitize())
		return connectErr
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	if _, err = pool.Exec(ctx, `
		CREATE TABLE scheduled_runs (
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			job_name TEXT NOT NULL,
			scheduled_at TIMESTAMPTZ NOT NULL,
			available_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			status TEXT NOT NULL DEFAULT 'pending',
			attempts INTEGER NOT NULL DEFAULT 0,
			max_attempts INTEGER NOT NULL DEFAULT 3,
			lease_owner TEXT,
			lease_expires_at TIMESTAMPTZ,
			heartbeat_at TIMESTAMPTZ,
			last_error TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			started_at TIMESTAMPTZ,
			finished_at TIMESTAMPTZ,
			UNIQUE (job_name, scheduled_at)
		)`); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `
		CREATE TABLE operational_process_heartbeats (
			process_name TEXT PRIMARY KEY,
			instance_id TEXT NOT NULL,
			heartbeat_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`); err != nil {
		t.Fatal(err)
	}

	repository := New(db.New(pool))
	scheduledAt := time.Now().UTC().Truncate(time.Minute)
	if err = repository.Enqueue(ctx, "job", scheduledAt, 2); err != nil {
		t.Fatal(err)
	}
	if err = repository.Enqueue(ctx, "job", scheduledAt, 2); err != nil {
		t.Fatal(err)
	}

	run, claimed, err := repository.Claim(ctx, "worker", time.Minute)
	if err != nil || !claimed {
		t.Fatalf("first claim = (%+v, %v, %v)", run, claimed, err)
	}
	if err = repository.ExtendLease(ctx, run, 2*time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, duplicateClaim, claimErr := repository.Claim(ctx, "other", time.Minute); claimErr != nil || duplicateClaim {
		t.Fatalf("duplicate claim = (%v, %v)", duplicateClaim, claimErr)
	}
	if err = repository.Fail(ctx, run, errors.New("retry"), 0); err != nil {
		t.Fatal(err)
	}

	run, claimed, err = repository.Claim(ctx, "worker", time.Minute)
	if err != nil || !claimed || run.Attempts != 2 {
		t.Fatalf("retry claim = (%+v, %v, %v)", run, claimed, err)
	}
	if err = repository.Fail(ctx, run, errors.New("terminal"), 0); err != nil {
		t.Fatal(err)
	}
	if _, claimed, err = repository.Claim(ctx, "worker", time.Minute); err != nil || claimed {
		t.Fatalf("terminal claim = (%v, %v)", claimed, err)
	}

	var status string
	var attempts int
	if err = pool.QueryRow(ctx, `SELECT status, attempts FROM scheduled_runs`).Scan(
		&status,
		&attempts,
	); err != nil {
		t.Fatal(err)
	}
	if status != "failed" || attempts != 2 {
		t.Fatalf("terminal state = %s/%d, want failed/2", status, attempts)
	}
	if err = repository.Enqueue(ctx, "lease-job", scheduledAt.Add(time.Minute), 2); err != nil {
		t.Fatal(err)
	}
	leaseRun, claimed, err := repository.Claim(ctx, "owner-1", time.Minute)
	if err != nil || !claimed {
		t.Fatalf("lease claim = (%+v, %v, %v)", leaseRun, claimed, err)
	}
	if _, err = pool.Exec(ctx, `
		UPDATE scheduled_runs SET lease_expires_at = NOW() - INTERVAL '1 second'
		WHERE id = $1`, leaseRun.ID); err != nil {
		t.Fatal(err)
	}
	leaseRun, claimed, err = repository.Claim(ctx, "owner-2", time.Minute)
	if err != nil || !claimed || leaseRun.Attempts != 2 {
		t.Fatalf("expired lease reclaim = (%+v, %v, %v)", leaseRun, claimed, err)
	}
	if err = repository.Complete(ctx, leaseRun); err != nil {
		t.Fatal(err)
	}
	if err = repository.Heartbeat(ctx, "sync_worker", "worker-1"); err != nil {
		t.Fatal(err)
	}
	heartbeat, exists, err := repository.LastHeartbeat(ctx, "sync_worker")
	if err != nil || !exists || heartbeat.IsZero() {
		t.Fatalf("heartbeat = (%s, %v, %v)", heartbeat, exists, err)
	}
	retried, err := db.New(pool).RetryAdminScheduledRun(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if retried.Status != "pending" || retried.Attempts != 0 {
		t.Fatalf(
			"manual retry state = %s/%d, want pending/0",
			retried.Status,
			retried.Attempts,
		)
	}
}
