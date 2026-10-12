package syncpipeline

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	syncmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/syncpipeline"
	syncpipelinerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/syncpipeline"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type integrationPermanentError struct{}

func (integrationPermanentError) Error() string   { return "permanent" }
func (integrationPermanentError) Retryable() bool { return false }

type integrationRetryAfterError struct{ delay time.Duration }

func (err integrationRetryAfterError) Error() string             { return "retry later" }
func (err integrationRetryAfterError) RetryAfter() time.Duration { return err.delay }

func assertTenderQueueState(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	id int64,
	wantStatus string,
	wantAttempts int,
	wantObservedAt time.Time,
) {
	t.Helper()
	var status string
	var attempts int
	var observedAt *time.Time
	var lastError *string
	if err := pool.QueryRow(ctx, `
		SELECT status, attempts, source_updated_at, last_error
		FROM tender_participant_sync_queue
		WHERE trd_buy_id = $1`, id).Scan(&status, &attempts, &observedAt, &lastError); err != nil {
		t.Fatal(err)
	}
	if status != wantStatus || attempts != wantAttempts || observedAt == nil ||
		!observedAt.Equal(wantObservedAt) || lastError != nil {
		t.Fatalf("tender queue = %s/%d/%v/%v, want %s/%d/%s/<nil>",
			status, attempts, observedAt, lastError, wantStatus, wantAttempts, wantObservedAt)
	}
}

const (
	statusPending   = "pending"
	statusRunning   = "running"
	statusCompleted = "completed"
	statusError     = "error"
)

func TestSyncPipelineConcurrentClaimsAndArchivalEnsure(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_SYNC_PIPELINE_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_SYNC_PIPELINE_INTEGRATION_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	adminPool, adminErr := pgxpool.New(ctx, dsn)
	if adminErr != nil {
		t.Fatalf("open integration admin pool: %v", adminErr)
	}
	defer adminPool.Close()

	schemaName := "sync_pipeline_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, schemaErr := adminPool.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schemaName}.Sanitize()); schemaErr != nil {
		t.Fatalf("create integration schema: %v", schemaErr)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		_, _ = adminPool.Exec(
			cleanupCtx,
			"DROP SCHEMA IF EXISTS "+pgx.Identifier{schemaName}.Sanitize()+" CASCADE",
		)
	})

	poolConfig, parseErr := pgxpool.ParseConfig(dsn)
	if parseErr != nil {
		t.Fatalf("parse integration pool config: %v", parseErr)
	}
	poolConfig.MaxConns = 10
	poolConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, connectErr := conn.Exec(ctx, "SET search_path TO "+pgx.Identifier{schemaName}.Sanitize())
		return connectErr
	}
	pool, poolErr := pgxpool.NewWithConfig(ctx, poolConfig)
	if poolErr != nil {
		t.Fatalf("open schema-scoped integration pool: %v", poolErr)
	}
	defer pool.Close()

	createSyncPipelineIntegrationSchema(t, ctx, pool)
	queries := db.New(pool)
	repository := syncpipelinerepo.NewRepository(
		pool,
		queries,
		func(tx pgx.Tx) syncpipelinerepo.Queries { return db.New(tx) },
	)

	t.Run("incremental enqueue is singleton and chunks are non-overlapping", func(t *testing.T) {
		if _, err := pool.Exec(ctx, "TRUNCATE contract_sync_chunks, contract_sync_runs"); err != nil {
			t.Fatal(err)
		}
		type result struct {
			runID  int64
			chunks int
			err    error
		}
		results := make(chan result, 2)
		for range 2 {
			go func() {
				runID, chunks, err := repository.EnqueueRange(
					ctx,
					syncmodel.RunModeIncremental,
					time.Date(2026, 1, 1, 18, 0, 0, 0, time.UTC),
					time.Date(2026, 1, 3, 9, 0, 0, 0, time.UTC),
					2,
				)
				results <- result{runID: runID, chunks: chunks, err: err}
			}()
		}
		created := 0
		for range 2 {
			enqueueResult := <-results
			if enqueueResult.err != nil {
				t.Fatal(enqueueResult.err)
			}
			if enqueueResult.runID != 0 {
				created++
				if enqueueResult.chunks != 2 {
					t.Fatalf("created chunks = %d, want 2", enqueueResult.chunks)
				}
			}
		}
		if created != 1 {
			t.Fatalf("created runs = %d, want 1", created)
		}

		rows, err := pool.Query(ctx, `SELECT sync_from, sync_to FROM contract_sync_chunks ORDER BY sync_from`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var ranges [][2]time.Time
		for rows.Next() {
			var from, to time.Time
			if err = rows.Scan(&from, &to); err != nil {
				t.Fatal(err)
			}
			ranges = append(ranges, [2]time.Time{from, to})
		}
		if len(ranges) != 2 || !ranges[0][1].AddDate(0, 0, 1).Equal(ranges[1][0]) {
			t.Fatalf("chunk ranges overlap or have a gap: %v", ranges)
		}
	})

	t.Run("tender enqueue is freshness aware and recovers dead letters", func(t *testing.T) {
		if _, err := pool.Exec(ctx, "TRUNCATE tender_participant_sync_queue"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "TRUNCATE tender_participant_sync_queue") })
		oldObservation := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		newObservation := oldObservation.AddDate(0, 0, 1)
		if err := repository.EnqueueTenderParticipants(ctx, []syncmodel.TenderObservation{
			{TrdBuyID: 10, ObservedAt: oldObservation},
			{TrdBuyID: 10, ObservedAt: newObservation},
		}); err != nil {
			t.Fatal(err)
		}
		ignoredObservation := newObservation.AddDate(0, 0, 1)
		for _, status := range []string{statusPending, statusRunning} {
			if _, err := pool.Exec(ctx, `
				UPDATE tender_participant_sync_queue
				SET status = $1, attempts = 2, last_error = 'keep'
				WHERE trd_buy_id = 10`, status); err != nil {
				t.Fatal(err)
			}
			if err := repository.EnqueueTenderParticipants(ctx, []syncmodel.TenderObservation{{TrdBuyID: 10, ObservedAt: ignoredObservation}}); err != nil {
				t.Fatal(err)
			}
			var gotStatus, lastError string
			var attempts int
			var observedAt time.Time
			if err := pool.QueryRow(ctx, `
				SELECT status, attempts, source_updated_at, last_error
				FROM tender_participant_sync_queue WHERE trd_buy_id = 10`).Scan(
				&gotStatus, &attempts, &observedAt, &lastError,
			); err != nil {
				t.Fatal(err)
			}
			if gotStatus != status || attempts != 2 || !observedAt.Equal(newObservation) || lastError != "keep" {
				t.Fatalf("%s enqueue mutated active job: %s/%d/%s/%q", status, gotStatus, attempts, observedAt, lastError)
			}
		}

		if _, err := pool.Exec(ctx, `
			UPDATE tender_participant_sync_queue
			SET status = 'completed', attempts = 3, last_error = NULL, completed_at = NOW()
			WHERE trd_buy_id = 10`); err != nil {
			t.Fatal(err)
		}
		if err := repository.EnqueueTenderParticipants(ctx, []syncmodel.TenderObservation{{TrdBuyID: 10, ObservedAt: oldObservation}}); err != nil {
			t.Fatal(err)
		}
		assertTenderQueueState(t, ctx, pool, 10, statusCompleted, 3, newObservation)

		newerObservation := ignoredObservation
		if err := repository.EnqueueTenderParticipants(ctx, []syncmodel.TenderObservation{{TrdBuyID: 10, ObservedAt: newerObservation}}); err != nil {
			t.Fatal(err)
		}
		assertTenderQueueState(t, ctx, pool, 10, statusPending, 0, newerObservation)

		if _, err := pool.Exec(ctx, `
			UPDATE tender_participant_sync_queue
			SET status = 'error', attempts = 3, last_error = 'dead'
			WHERE trd_buy_id = 10`); err != nil {
			t.Fatal(err)
		}
		if err := repository.EnqueueTenderParticipants(ctx, []syncmodel.TenderObservation{{TrdBuyID: 10}}); err != nil {
			t.Fatal(err)
		}
		if err := repository.EnqueueTenderParticipants(ctx, []syncmodel.TenderObservation{{TrdBuyID: 10, ObservedAt: newerObservation}}); err != nil {
			t.Fatal(err)
		}
		var status, lastError string
		var attempts int
		var observedAt time.Time
		if err := pool.QueryRow(ctx, `
			SELECT status, attempts, source_updated_at, last_error
			FROM tender_participant_sync_queue WHERE trd_buy_id = 10`).Scan(
			&status, &attempts, &observedAt, &lastError,
		); err != nil {
			t.Fatal(err)
		}
		if status != statusError || attempts != 3 || !observedAt.Equal(newerObservation) || lastError != "dead" {
			t.Fatalf("unchanged terminal error = %s/%d/%s/%q", status, attempts, observedAt, lastError)
		}

		terminalRecovery := newerObservation.AddDate(0, 0, 1)
		if err := repository.EnqueueTenderParticipants(ctx, []syncmodel.TenderObservation{{TrdBuyID: 10, ObservedAt: terminalRecovery}}); err != nil {
			t.Fatal(err)
		}
		assertTenderQueueState(t, ctx, pool, 10, statusPending, 0, terminalRecovery)
	})

	t.Run("legacy tender freshness recovery preserves inactive observations and active leases", func(t *testing.T) {
		observation := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
		for _, tc := range []struct {
			name       string
			status     string
			storedAt   *time.Time
			incomingAt time.Time
			recover    bool
		}{
			{name: "legacy error with known date", status: statusError, incomingAt: observation, recover: true},
			{name: "legacy error without date", status: statusError},
			{name: "error without incoming date", status: statusError, storedAt: &observation},
			{name: "error with unchanged date", status: statusError, storedAt: &observation, incomingAt: observation},
			{name: "error with older date", status: statusError, storedAt: &observation, incomingAt: observation.AddDate(0, 0, -1)},
			{name: "legacy completed with known date", status: statusCompleted, incomingAt: observation, recover: true},
			{name: "legacy completed without date", status: statusCompleted},
			{name: "legacy pending with known date", status: statusPending, incomingAt: observation},
			{name: "legacy running with known date", status: statusRunning, incomingAt: observation},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := pool.Exec(ctx, "TRUNCATE tender_participant_sync_queue"); err != nil {
					t.Fatal(err)
				}
				if _, err := pool.Exec(ctx, `
					INSERT INTO tender_participant_sync_queue
						(trd_buy_id, status, source_updated_at, attempts, last_error, lease_owner, leased_until)
					VALUES (11, $1, $2, 3, 'dead', 'worker', NOW() + INTERVAL '1 hour')`, tc.status, tc.storedAt); err != nil {
					t.Fatal(err)
				}
				var before, after string
				const snapshot = `SELECT row_to_json(q)::text FROM tender_participant_sync_queue q WHERE trd_buy_id = 11`
				if err := pool.QueryRow(ctx, snapshot).Scan(&before); err != nil {
					t.Fatal(err)
				}
				if err := repository.EnqueueTenderParticipants(ctx, []syncmodel.TenderObservation{{TrdBuyID: 11, ObservedAt: tc.incomingAt}}); err != nil {
					t.Fatal(err)
				}
				if tc.recover {
					assertTenderQueueState(t, ctx, pool, 11, statusPending, 0, observation)
					var leaseCleared bool
					if err := pool.QueryRow(ctx, `SELECT lease_owner IS NULL AND leased_until IS NULL
						FROM tender_participant_sync_queue WHERE trd_buy_id = 11`).Scan(&leaseCleared); err != nil {
						t.Fatal(err)
					}
					if !leaseCleared {
						t.Fatal("recovered tender retained its lease")
					}
				} else {
					if err := pool.QueryRow(ctx, snapshot).Scan(&after); err != nil {
						t.Fatal(err)
					}
					if after != before {
						t.Fatalf("enqueue changed tender: before %s, after %s", before, after)
					}
				}
			})
		}
		t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "TRUNCATE tender_participant_sync_queue") })
	})

	t.Run("contract failure backs off and exhausts parent run", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			TRUNCATE contract_sync_chunks, contract_sync_runs;
			INSERT INTO contract_sync_runs (id, status) VALUES (700, 'running');
			INSERT INTO contract_sync_chunks (
				id, run_id, sync_from, sync_to, status, attempts, lease_owner, leased_until
			) VALUES (700, 700, NOW(), NOW(), 'running', 1, 'worker', NOW() + INTERVAL '1 hour')`); err != nil {
			t.Fatal(err)
		}
		before := time.Now()
		if err := repository.FailChunk(
			ctx,
			syncmodel.Chunk{ID: 700, LeaseOwner: "worker"},
			integrationRetryAfterError{delay: 25 * time.Minute},
		); err != nil {
			t.Fatal(err)
		}
		var retryAt time.Time
		if err := pool.QueryRow(ctx, `SELECT leased_until FROM contract_sync_chunks WHERE id = 700`).Scan(&retryAt); err != nil {
			t.Fatal(err)
		}
		if retryAt.Before(before.Add(24 * time.Minute)) {
			t.Fatalf("Retry-After was not honored: %s", retryAt)
		}

		if _, err := pool.Exec(ctx, `
			UPDATE contract_sync_chunks
			SET status = 'running', attempts = 2, lease_owner = 'worker', leased_until = NOW() + INTERVAL '1 hour'
			WHERE id = 700`); err != nil {
			t.Fatal(err)
		}
		before = time.Now()
		if err := repository.FailChunk(ctx, syncmodel.Chunk{ID: 700, LeaseOwner: "worker"}, errors.New("temporary again")); err != nil {
			t.Fatal(err)
		}
		if err := pool.QueryRow(ctx, `SELECT leased_until FROM contract_sync_chunks WHERE id = 700`).Scan(&retryAt); err != nil {
			t.Fatal(err)
		}
		if retryAt.Before(before.Add(19 * time.Minute)) {
			t.Fatalf("second retry did not back off: %s", retryAt)
		}
		if _, err := pool.Exec(ctx, `
			UPDATE contract_sync_chunks
			SET status = 'running', attempts = 3, lease_owner = 'worker', leased_until = NOW() + INTERVAL '1 hour'
			WHERE id = 700`); err != nil {
			t.Fatal(err)
		}
		if err := repository.FailChunk(ctx, syncmodel.Chunk{ID: 700, LeaseOwner: "worker"}, integrationPermanentError{}); err != nil {
			t.Fatal(err)
		}
		if err := queries.CompleteReadyContractSyncRuns(ctx, db.CompleteReadyContractSyncRunsParams{
			CompletedStatus: statusCompleted, RunningStatus: statusRunning, ErrorStatus: statusError, PendingStatus: statusPending,
		}); err != nil {
			t.Fatal(err)
		}
		var status string
		var attempts int
		var errorMessage *string
		if err := pool.QueryRow(ctx, `
			SELECT r.status, c.attempts, r.error_message
			FROM contract_sync_runs r JOIN contract_sync_chunks c ON c.run_id = r.id
			WHERE r.id = 700`).Scan(&status, &attempts, &errorMessage); err != nil {
			t.Fatal(err)
		}
		if status != statusError || attempts != 3 || errorMessage == nil || !strings.Contains(*errorMessage, "permanent") {
			t.Fatalf("terminal run = %s/%d/%v", status, attempts, errorMessage)
		}
		retried, err := queries.RetryAdminDeadLetterContractSyncTasks(
			ctx,
			db.RetryAdminDeadLetterContractSyncTasksParams{
				PendingStatus: statusPending, TaskIds: []int64{700},
				ErrorStatus: statusError, RunningStatus: statusRunning,
			},
		)
		if err != nil || retried != 1 {
			t.Fatalf("retry dead letter = %d, %v", retried, err)
		}
		var chunkStatus string
		if scanErr := pool.QueryRow(ctx, `
			SELECT r.status, c.status, c.attempts, r.error_message
			FROM contract_sync_runs r JOIN contract_sync_chunks c ON c.run_id = r.id
			WHERE r.id = 700`).Scan(&status, &chunkStatus, &attempts, &errorMessage); scanErr != nil {
			t.Fatal(scanErr)
		}
		if status != statusRunning || chunkStatus != statusPending || attempts != 0 || errorMessage != nil {
			t.Fatalf("recovered run = %s/%s/%d/%v", status, chunkStatus, attempts, errorMessage)
		}
	})

	t.Run("failed incremental run does not block the next enqueue", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			TRUNCATE contract_sync_chunks, contract_sync_runs;
			INSERT INTO contract_sync_runs (id, mode, status) VALUES (710, 'incremental', 'error')`); err != nil {
			t.Fatal(err)
		}
		syncTo := time.Now().UTC()
		runID, chunks, err := repository.EnqueueRange(
			ctx,
			syncmodel.RunModeIncremental,
			syncTo.AddDate(0, 0, -2),
			syncTo,
			1,
		)
		if err != nil {
			t.Fatal(err)
		}
		if runID == 0 || chunks == 0 {
			t.Fatalf("enqueue after failed run = run %d with %d chunks", runID, chunks)
		}
	})

	t.Run("run waits for siblings and retry resumes all exhausted tasks", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			TRUNCATE contract_sync_chunks, contract_sync_runs;
			INSERT INTO contract_sync_runs (id, mode, status) VALUES (701, 'incremental', 'running');
			INSERT INTO contract_sync_chunks (id, run_id, sync_from, sync_to, status, attempts, last_error)
			VALUES (701, 701, NOW(), NOW(), 'error', 3, 'failed'),
			       (702, 701, NOW() + INTERVAL '1 day', NOW() + INTERVAL '1 day', 'pending', 0, NULL),
			       (703, 701, NOW() + INTERVAL '2 days', NOW() + INTERVAL '2 days', 'error', 3, 'failed')`); err != nil {
			t.Fatal(err)
		}
		params := db.CompleteReadyContractSyncRunsParams{
			CompletedStatus: statusCompleted, RunningStatus: statusRunning,
			ErrorStatus: statusError, PendingStatus: statusPending,
		}
		if err := queries.CompleteReadyContractSyncRuns(ctx, params); err != nil {
			t.Fatal(err)
		}
		var status string
		if err := pool.QueryRow(ctx, `SELECT status FROM contract_sync_runs WHERE id = 701`).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != statusRunning {
			t.Fatalf("run failed before pending sibling finished: %s", status)
		}
		if _, err := pool.Exec(ctx, `UPDATE contract_sync_chunks SET status = 'completed' WHERE id = 702`); err != nil {
			t.Fatal(err)
		}
		if err := queries.CompleteReadyContractSyncRuns(ctx, params); err != nil {
			t.Fatal(err)
		}
		if err := pool.QueryRow(ctx, `SELECT status FROM contract_sync_runs WHERE id = 701`).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != statusError {
			t.Fatalf("finished run status = %s, want error", status)
		}
		retried, err := queries.RetryAdminDeadLetterContractSyncTasks(ctx, db.RetryAdminDeadLetterContractSyncTasksParams{
			PendingStatus: statusPending, ErrorStatus: statusError,
			RunningStatus: statusRunning, TaskIds: []int64{701},
		})
		if err != nil || retried != 2 {
			t.Fatalf("run retry = %d, %v; want 2", retried, err)
		}
		var pending int
		if err = pool.QueryRow(ctx, `SELECT COUNT(*) FROM contract_sync_chunks WHERE run_id = 701 AND status = 'pending' AND attempts = 0`).Scan(&pending); err != nil {
			t.Fatal(err)
		}
		if err = pool.QueryRow(ctx, `SELECT status FROM contract_sync_runs WHERE id = 701`).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != statusRunning || pending != 2 {
			t.Fatalf("resumed run = %s with %d pending tasks", status, pending)
		}
	})

	t.Run("run completion advances watermark atomically and monotonically", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			INSERT INTO cron_info (entity_type, last_sync_time)
			VALUES ('contract', '2026-01-02T00:00:00Z');
			INSERT INTO contract_sync_runs (id, mode, sync_from, sync_to, status)
			VALUES (900, 'incremental', '2026-01-01T00:00:00Z', '2026-01-03T00:00:00Z', 'running');
			INSERT INTO contract_sync_chunks (id, run_id, sync_from, sync_to, status)
			VALUES (900, 900, '2026-01-01T00:00:00Z', '2026-01-03T00:00:00Z', 'completed')`); err != nil {
			t.Fatal(err)
		}
		if err := queries.CompleteReadyContractSyncRuns(ctx, db.CompleteReadyContractSyncRunsParams{
			CompletedStatus: statusCompleted,
			RunningStatus:   statusRunning,
			ErrorStatus:     statusError,
			PendingStatus:   statusPending,
		}); err != nil {
			t.Fatal(err)
		}

		var status string
		var watermark time.Time
		if err := pool.QueryRow(ctx, `
			SELECT run.status, info.last_sync_time
			FROM contract_sync_runs run
			CROSS JOIN cron_info info
			WHERE run.id = 900 AND info.entity_type = 'contract'`).Scan(
			&status,
			&watermark,
		); err != nil {
			t.Fatal(err)
		}
		if status != statusCompleted || !watermark.Equal(time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)) {
			t.Fatalf("completion state = %s/%s", status, watermark)
		}
	})

	t.Run("archival ensure starts sparse years at zero and preserves checkpoints", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			INSERT INTO contracts (id, fin_year) VALUES (11, 2020), (21, 2021);
			INSERT INTO archival_contract_sync_tasks (fin_year, cursor_after, status)
			VALUES (2020, 777, 'completed'), (2019, 888, 'running')`); err != nil {
			t.Fatalf("seed archival fixtures: %v", err)
		}

		var wg sync.WaitGroup
		errCh := make(chan error, 8)
		for range 8 {
			wg.Go(func() {
				errCh <- queries.EnsureArchivalContractSyncTasks(
					ctx,
					db.EnsureArchivalContractSyncTasksParams{
						PendingStatus: statusPending,
						StartYear:     2019,
						EndYear:       2022,
					},
				)
			})
		}
		wg.Wait()
		close(errCh)
		for ensureErr := range errCh {
			if ensureErr != nil {
				t.Fatalf("concurrent archival ensure: %v", ensureErr)
			}
		}

		rows, err := pool.Query(ctx, `
			SELECT fin_year, cursor_after
			FROM archival_contract_sync_tasks
			ORDER BY fin_year`)
		if err != nil {
			t.Fatalf("read archival tasks: %v", err)
		}
		defer rows.Close()
		got := make(map[int]int64)
		for rows.Next() {
			var year int
			var cursor int64
			if err = rows.Scan(&year, &cursor); err != nil {
				t.Fatalf("scan archival task: %v", err)
			}
			got[year] = cursor
		}
		if err = rows.Err(); err != nil {
			t.Fatalf("iterate archival tasks: %v", err)
		}
		want := map[int]int64{2019: 888, 2020: 777, 2021: 0, 2022: 0}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("archival tasks = %v, want %v", got, want)
		}

		// A date-filtered import saved 21; the archival source also has unseen 12.
		// Model its keyset page locally: seeding from MAX(id) makes this page empty.
		if _, err = pool.Exec(ctx, `
			INSERT INTO contracts (id, fin_year)
			SELECT source.id, 2021 FROM (VALUES (12::bigint), (21::bigint)) source(id)
			WHERE source.id > $1
			ON CONFLICT (id) DO NOTHING`, got[2021]); err != nil {
			t.Fatalf("save simulated archival page: %v", err)
		}
		var recovered bool
		if err = pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM contracts WHERE id = 12)`).Scan(&recovered); err != nil {
			t.Fatal(err)
		}
		if !recovered {
			t.Fatal("new archival task skipped lower source ID 12 after sparse import of ID 21")
		}
	})

	t.Run("archival checkpoint resets attempts across partial batches", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			TRUNCATE archival_contract_sync_tasks;
			INSERT INTO archival_contract_sync_tasks (id, fin_year, status)
			VALUES (350, 2350, 'pending')`); err != nil {
			t.Fatalf("seed archival partial batch task: %v", err)
		}

		for cycle := range 4 {
			owner := fmt.Sprintf("partial-batch-%d:%s", cycle, uuid.NewString())
			claimed, err := queries.ClaimArchivalContractSyncTasks(
				ctx,
				db.ClaimArchivalContractSyncTasksParams{
					RunningStatus: statusRunning,
					LeaseOwner:    &owner,
					LeaseSeconds:  900,
					PendingStatus: statusPending,
					ErrorStatus:   statusError,
					Limit:         1,
				},
			)
			if err != nil || len(claimed) != 1 || claimed[0].ID != 350 {
				t.Fatalf("claim archival partial batch %d = %+v, %v", cycle, claimed, err)
			}
			if claimed[0].Attempts != 1 {
				t.Fatalf("claim archival partial batch %d attempts = %d, want 1", cycle, claimed[0].Attempts)
			}

			cursorAfter := int64(cycle + 1)
			rows, err := queries.CheckpointArchivalContractSyncTask(
				ctx,
				db.CheckpointArchivalContractSyncTaskParams{
					CursorAfter:     cursorAfter,
					ContractsSynced: 1,
					LeaseSeconds:    900,
					ID:              350,
					RunningStatus:   statusRunning,
					LeaseOwner:      &owner,
				},
			)
			if err != nil || rows != 1 {
				t.Fatalf("checkpoint archival partial batch %d affected %d rows, error %v", cycle, rows, err)
			}

			var attempts int
			var storedCursor int64
			var contractsSynced int
			if err = pool.QueryRow(ctx, `
				SELECT attempts, cursor_after, contracts_synced
				FROM archival_contract_sync_tasks
				WHERE id = 350`).Scan(&attempts, &storedCursor, &contractsSynced); err != nil {
				t.Fatalf("read archival partial batch %d checkpoint: %v", cycle, err)
			}
			if attempts != 0 || storedCursor != cursorAfter || contractsSynced != cycle+1 {
				t.Fatalf(
					"archival partial batch %d attempts/cursor/synced = %d/%d/%d, want 0/%d/%d",
					cycle,
					attempts,
					storedCursor,
					contractsSynced,
					cursorAfter,
					cycle+1,
				)
			}

			rows, err = queries.ReleaseArchivalContractSyncTask(
				ctx,
				db.ReleaseArchivalContractSyncTaskParams{
					PendingStatus: statusPending,
					ID:            350,
					RunningStatus: statusRunning,
					LeaseOwner:    &owner,
				},
			)
			if err != nil || rows != 1 {
				t.Fatalf("release archival partial batch %d affected %d rows, error %v", cycle, rows, err)
			}
		}
	})

	t.Run("partial indexes support production-shaped status branches", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			INSERT INTO tender_participant_sync_queue (trd_buy_id, status)
			SELECT generated_id, 'completed'
			FROM generate_series(1, 100000) generated_id;
			INSERT INTO tender_participant_sync_queue (trd_buy_id, status, leased_until) VALUES
				(100001, 'error', NOW() + INTERVAL '1 hour'),
				(100002, 'error', NULL),
				(100003, 'running', NOW() - INTERVAL '1 hour'),
				(100004, 'running', NOW() + INTERVAL '1 hour'),
				(100005, 'pending', NULL),
				(100010, 'pending', NULL);
			ANALYZE tender_participant_sync_queue`); err != nil {
			t.Fatalf("seed production-shaped queue: %v", err)
		}

		assertClaimIndexCount(t, ctx, pool, 4)
		if _, err := pool.Exec(
			ctx,
			"DROP INDEX idx_tender_participant_sync_queue_claim",
		); err != nil {
			t.Fatalf("retire superseded composite claim index: %v", err)
		}

		assertFullClaimPlanUsesIndexes(t, ctx, pool, []string{
			"idx_tender_participant_sync_pending_claim",
			"idx_tender_participant_sync_error_claim",
			"idx_tender_participant_sync_running_claim",
		})
		assertClaimIndexCount(t, ctx, pool, 3)
	})

	t.Run("concurrent claimers are bounded fair and duplicate-free", func(t *testing.T) {
		type claimResult struct {
			ids []int64
			err error
		}
		start := make(chan struct{})
		results := make(chan claimResult, 2)
		for worker := range 2 {
			go func() {
				<-start
				owner := fmt.Sprintf("worker-%d:%s", worker, uuid.NewString())
				rows, claimErr := queries.ClaimTenderParticipantSyncJobs(
					ctx,
					db.ClaimTenderParticipantSyncJobsParams{
						RunningStatus: statusRunning,
						LeaseOwner:    &owner,
						LeaseSeconds:  900,
						Limit:         2,
					},
				)
				result := claimResult{err: claimErr}
				for _, row := range rows {
					result.ids = append(result.ids, row.TrdBuyID)
				}
				results <- result
			}()
		}
		close(start)

		allIDs := make([]int64, 0, 4)
		seen := make(map[int64]struct{}, 4)
		for range 2 {
			result := <-results
			if result.err != nil {
				t.Fatalf("concurrent claim: %v", result.err)
			}
			if len(result.ids) > 2 {
				t.Fatalf("claim returned %d rows, want at most 2", len(result.ids))
			}
			for _, id := range result.ids {
				if _, duplicate := seen[id]; duplicate {
					t.Fatalf("job %d was claimed more than once", id)
				}
				seen[id] = struct{}{}
				allIDs = append(allIDs, id)
			}
		}
		slices.Sort(allIDs)
		want := []int64{100002, 100003, 100005, 100010}
		if fmt.Sprint(allIDs) != fmt.Sprint(want) {
			t.Fatalf("claimed IDs = %v, want %v", allIDs, want)
		}

		var completedCount int
		if err := pool.QueryRow(
			ctx,
			"SELECT COUNT(*) FROM tender_participant_sync_queue WHERE status = 'completed'",
		).Scan(&completedCount); err != nil {
			t.Fatalf("count completed dedupe rows: %v", err)
		}
		if completedCount != 100000 {
			t.Fatalf("completed dedupe rows = %d, want 100000", completedCount)
		}
	})

	t.Run("claim progresses beyond more locked rows than the former multiplier", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			TRUNCATE tender_participant_sync_queue;
			INSERT INTO tender_participant_sync_queue (trd_buy_id, status)
			SELECT id, 'pending' FROM generate_series(1, 20) id`); err != nil {
			t.Fatalf("seed lock-heavy claim queue: %v", err)
		}

		locker, err := pool.Begin(ctx)
		if err != nil {
			t.Fatalf("begin queue locker: %v", err)
		}
		defer func() { _ = locker.Rollback(context.Background()) }()
		if _, err = locker.Exec(ctx, `
			UPDATE tender_participant_sync_queue
			SET updated_at = updated_at
			WHERE trd_buy_id <= 12`); err != nil {
			t.Fatalf("lock queue head: %v", err)
		}

		owner := "fair-owner:" + uuid.NewString()
		claimed, err := queries.ClaimTenderParticipantSyncJobs(
			ctx,
			db.ClaimTenderParticipantSyncJobsParams{
				RunningStatus: statusRunning,
				LeaseOwner:    &owner,
				LeaseSeconds:  900,
				Limit:         2,
			},
		)
		if err != nil {
			t.Fatalf("claim beyond locked queue head: %v", err)
		}
		got := make([]int64, 0, len(claimed))
		for _, row := range claimed {
			got = append(got, row.TrdBuyID)
		}
		want := []int64{13, 14}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("claim beyond locked queue head = %v, want %v", got, want)
		}
		if err = locker.Rollback(ctx); err != nil {
			t.Fatalf("release queue head locks: %v", err)
		}
	})

	t.Run("claim rechecks eligibility after candidate discovery", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			TRUNCATE tender_participant_sync_queue;
			INSERT INTO tender_participant_sync_queue (trd_buy_id, status)
			VALUES (1, 'pending')`); err != nil {
			t.Fatalf("seed eligibility race: %v", err)
		}

		barrierConn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("acquire eligibility barrier connection: %v", err)
		}
		defer barrierConn.Release()
		barrierKey := time.Now().UnixNano()
		if _, err = barrierConn.Exec(ctx, "SELECT pg_advisory_lock($1)", barrierKey); err != nil {
			t.Fatalf("lock eligibility barrier: %v", err)
		}
		defer func() {
			_, _ = barrierConn.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", barrierKey)
		}()

		claimConn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("acquire eligibility claimant connection: %v", err)
		}
		defer claimConn.Release()
		var claimantPID int32
		if err = claimConn.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&claimantPID); err != nil {
			t.Fatalf("read eligibility claimant backend pid: %v", err)
		}

		type claimResult struct {
			ids []int64
			err error
		}
		resultCh := make(chan claimResult, 1)
		owner := "eligibility-owner:" + uuid.NewString()
		go func() {
			ids, claimErr := runBarrierClaim(ctx, claimConn, owner, barrierKey)
			resultCh <- claimResult{ids: ids, err: claimErr}
		}()

		waitForAdvisoryLockWait(t, ctx, pool, claimantPID)
		if _, err = pool.Exec(ctx, `
			UPDATE tender_participant_sync_queue
			SET status = 'completed'
			WHERE trd_buy_id = 1`); err != nil {
			t.Fatalf("make discovered candidate ineligible: %v", err)
		}
		if _, err = barrierConn.Exec(ctx, "SELECT pg_advisory_unlock($1)", barrierKey); err != nil {
			t.Fatalf("release eligibility barrier: %v", err)
		}

		result := <-resultCh
		if result.err != nil {
			t.Fatalf("claim after eligibility change: %v", result.err)
		}
		if len(result.ids) != 0 {
			t.Fatalf("claimed ineligible discovered candidates %v", result.ids)
		}
		var status string
		var attempts int
		var leaseOwner *string
		if err = pool.QueryRow(ctx, `
			SELECT status, attempts, lease_owner
			FROM tender_participant_sync_queue
			WHERE trd_buy_id = 1`).Scan(&status, &attempts, &leaseOwner); err != nil {
			t.Fatalf("read ineligible discovered candidate: %v", err)
		}
		if status != statusCompleted || attempts != 0 || leaseOwner != nil {
			t.Fatalf(
				"ineligible candidate status/attempts/owner = %q/%d/%v, want %q/0/<nil>",
				status,
				attempts,
				leaseOwner,
				statusCompleted,
			)
		}
	})

	t.Run("expired owners cannot mutate any leased queue", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			TRUNCATE contract_sync_chunks, contract_sync_runs, tender_participant_sync_queue,
				archival_contract_sync_tasks;
			INSERT INTO contract_sync_runs (id) VALUES (1);
			INSERT INTO contract_sync_chunks (
				id, run_id, sync_from, sync_to, status, lease_owner, leased_until
			) SELECT id, 1, NOW() - INTERVAL '1 day' + id * INTERVAL '1 second', NOW(), 'running', 'expired-owner',
				NOW() - INTERVAL '1 minute'
			FROM generate_series(101, 103) id;
			INSERT INTO tender_participant_sync_queue (
				trd_buy_id, status, lease_owner, leased_until
			) SELECT id, 'running', 'expired-owner', NOW() - INTERVAL '1 minute'
			FROM generate_series(201, 202) id;
			INSERT INTO archival_contract_sync_tasks (
				id, fin_year, status, lease_owner, leased_until
			) SELECT id, 2100 + id, 'running', 'expired-owner', NOW() - INTERVAL '1 minute'
			FROM generate_series(301, 304) id`); err != nil {
			t.Fatalf("seed expired queue leases: %v", err)
		}

		owner := "expired-owner"
		errText := "failed"
		mutations := []struct {
			name string
			run  func() (int64, error)
		}{
			{
				name: "checkpoint contract chunk",
				run: func() (int64, error) {
					return queries.CheckpointContractSyncChunk(ctx, db.CheckpointContractSyncChunkParams{
						CursorAfter: 1, ContractsSynced: 1, LeaseSeconds: 900, ID: 101,
						RunningStatus: statusRunning, LeaseOwner: &owner,
					})
				},
			},
			{
				name: "complete contract chunk",
				run: func() (int64, error) {
					return queries.CompleteContractSyncChunk(ctx, db.CompleteContractSyncChunkParams{
						Status: statusCompleted, ID: 102, RunningStatus: statusRunning, LeaseOwner: &owner,
					})
				},
			},
			{
				name: "fail contract chunk",
				run: func() (int64, error) {
					return queries.FailContractSyncChunk(ctx, db.FailContractSyncChunkParams{
						Status: statusError, RetryDelaySeconds: 600, Terminal: false, LastError: &errText, ID: 103,
						RunningStatus: statusRunning, LeaseOwner: &owner,
					})
				},
			},
			{
				name: "complete tender job",
				run: func() (int64, error) {
					return queries.CompleteTenderParticipantSyncJob(ctx, db.CompleteTenderParticipantSyncJobParams{
						Status: statusCompleted, TrdBuyID: 201,
						RunningStatus: statusRunning, LeaseOwner: &owner,
					})
				},
			},
			{
				name: "fail tender job",
				run: func() (int64, error) {
					return queries.FailTenderParticipantSyncJob(ctx, db.FailTenderParticipantSyncJobParams{
						Status: statusError, RetryDelaySeconds: 600, Terminal: false, LastError: &errText, TrdBuyID: 202,
						RunningStatus: statusRunning, LeaseOwner: &owner,
					})
				},
			},
			{
				name: "checkpoint archival task",
				run: func() (int64, error) {
					return queries.CheckpointArchivalContractSyncTask(ctx, db.CheckpointArchivalContractSyncTaskParams{
						CursorAfter: 1, ContractsSynced: 1, LeaseSeconds: 900, ID: 301,
						RunningStatus: statusRunning, LeaseOwner: &owner,
					})
				},
			},
			{
				name: "release archival task",
				run: func() (int64, error) {
					return queries.ReleaseArchivalContractSyncTask(ctx, db.ReleaseArchivalContractSyncTaskParams{
						PendingStatus: statusPending, ID: 302,
						RunningStatus: statusRunning, LeaseOwner: &owner,
					})
				},
			},
			{
				name: "complete archival task",
				run: func() (int64, error) {
					return queries.CompleteArchivalContractSyncTask(ctx, db.CompleteArchivalContractSyncTaskParams{
						Status: statusCompleted, ID: 303,
						RunningStatus: statusRunning, LeaseOwner: &owner,
					})
				},
			},
			{
				name: "fail archival task",
				run: func() (int64, error) {
					return queries.FailArchivalContractSyncTask(ctx, db.FailArchivalContractSyncTaskParams{
						Status: statusError, RetryDelaySeconds: 600, LastError: &errText, ID: 304,
						RunningStatus: statusRunning, LeaseOwner: &owner,
					})
				},
			},
		}
		for _, mutation := range mutations {
			rows, err := mutation.run()
			if err != nil || rows != 0 {
				t.Fatalf("%s affected %d rows with expired ownership, error %v", mutation.name, rows, err)
			}
		}
	})

	t.Run("expired checkpoint cannot win concurrent reclaim", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			TRUNCATE archival_contract_sync_tasks;
			INSERT INTO archival_contract_sync_tasks (
				id, fin_year, status, lease_owner, leased_until
			) VALUES (400, 2400, 'running', 'expired-owner', NOW() - INTERVAL '1 minute')`); err != nil {
			t.Fatalf("seed reclaim race: %v", err)
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatalf("begin reclaimer transaction: %v", err)
		}
		defer func() { _ = tx.Rollback(context.Background()) }()
		newOwner := "new-owner:" + uuid.NewString()
		claimed, err := db.New(tx).ClaimArchivalContractSyncTasks(
			ctx,
			db.ClaimArchivalContractSyncTasksParams{
				RunningStatus: statusRunning,
				LeaseOwner:    &newOwner,
				LeaseSeconds:  900,
				PendingStatus: statusPending,
				ErrorStatus:   statusError,
				Limit:         1,
			},
		)
		if err != nil || len(claimed) != 1 || claimed[0].ID != 400 {
			t.Fatalf("claim expired archival task in transaction = %+v, %v", claimed, err)
		}

		checkpointResult := make(chan struct {
			rows int64
			err  error
		}, 1)
		oldOwner := "expired-owner"
		go func() {
			rows, checkpointErr := queries.CheckpointArchivalContractSyncTask(
				ctx,
				db.CheckpointArchivalContractSyncTaskParams{
					CursorAfter: 999, ContractsSynced: 1, LeaseSeconds: 900, ID: 400,
					RunningStatus: statusRunning, LeaseOwner: &oldOwner,
				},
			)
			checkpointResult <- struct {
				rows int64
				err  error
			}{rows: rows, err: checkpointErr}
		}()

		if err = tx.Commit(ctx); err != nil {
			t.Fatalf("commit reclaim: %v", err)
		}
		select {
		case result := <-checkpointResult:
			if result.err != nil || result.rows != 0 {
				t.Fatalf("concurrent expired checkpoint affected %d rows, error %v", result.rows, result.err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("expired checkpoint did not finish after reclaim committed")
		}

		var cursorAfter int64
		var leaseOwner *string
		if err = pool.QueryRow(ctx, `
			SELECT cursor_after, lease_owner
			FROM archival_contract_sync_tasks
			WHERE id = 400`).Scan(&cursorAfter, &leaseOwner); err != nil {
			t.Fatalf("read reclaimed archival task: %v", err)
		}
		if cursorAfter != 0 || leaseOwner == nil || *leaseOwner != newOwner {
			t.Fatalf("reclaimed task cursor/owner = %d/%v, want 0/%q", cursorAfter, leaseOwner, newOwner)
		}
	})

	t.Run("stale lease owner cannot complete reclaimed job", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			TRUNCATE tender_participant_sync_queue;
			INSERT INTO tender_participant_sync_queue (
				trd_buy_id, status, lease_owner, leased_until
			) VALUES (42, 'running', 'old-owner', NOW() - INTERVAL '1 minute')`); err != nil {
			t.Fatalf("seed stale lease: %v", err)
		}
		oldOwner := "old-owner"
		expiredRows, err := queries.CompleteTenderParticipantSyncJob(
			ctx,
			db.CompleteTenderParticipantSyncJobParams{
				Status:        statusCompleted,
				TrdBuyID:      42,
				RunningStatus: statusRunning,
				LeaseOwner:    &oldOwner,
			},
		)
		if err != nil || expiredRows != 0 {
			t.Fatalf("expired completion affected %d rows before reclaim, error %v", expiredRows, err)
		}

		newOwner := "new-owner:" + uuid.NewString()
		claimed, err := queries.ClaimTenderParticipantSyncJobs(
			ctx,
			db.ClaimTenderParticipantSyncJobsParams{
				RunningStatus: statusRunning,
				LeaseOwner:    &newOwner,
				LeaseSeconds:  900,
				Limit:         1,
			},
		)
		if err != nil || len(claimed) != 1 || claimed[0].TrdBuyID != 42 {
			t.Fatalf("reclaim stale job = %+v, %v", claimed, err)
		}

		staleRows, err := queries.CompleteTenderParticipantSyncJob(
			ctx,
			db.CompleteTenderParticipantSyncJobParams{
				Status:        statusCompleted,
				TrdBuyID:      42,
				RunningStatus: statusRunning,
				LeaseOwner:    &oldOwner,
			},
		)
		if err != nil || staleRows != 0 {
			t.Fatalf("stale completion affected %d rows, error %v", staleRows, err)
		}
		currentRows, err := queries.CompleteTenderParticipantSyncJob(
			ctx,
			db.CompleteTenderParticipantSyncJobParams{
				Status:        statusCompleted,
				TrdBuyID:      42,
				RunningStatus: statusRunning,
				LeaseOwner:    &newOwner,
			},
		)
		if err != nil || currentRows != 1 {
			t.Fatalf("current completion affected %d rows, error %v", currentRows, err)
		}
	})
}

func createSyncPipelineIntegrationSchema(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	t.Helper()
	_, err := pool.Exec(ctx, `
		CREATE TABLE contracts (
			id BIGINT PRIMARY KEY,
			fin_year INT NOT NULL
		);
		CREATE TABLE contract_sync_runs (
			id BIGSERIAL PRIMARY KEY,
			mode TEXT NOT NULL DEFAULT 'incremental',
			sync_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			sync_to TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			status TEXT NOT NULL DEFAULT 'running',
			error_message TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMPTZ
		);
		CREATE TABLE cron_info (
			entity_type TEXT PRIMARY KEY,
			last_sync_time TIMESTAMPTZ
		);
		CREATE TABLE contract_sync_chunks (
			id BIGSERIAL PRIMARY KEY,
			run_id BIGINT NOT NULL REFERENCES contract_sync_runs (id),
			sync_from TIMESTAMPTZ NOT NULL,
			sync_to TIMESTAMPTZ NOT NULL,
			cursor_after BIGINT NOT NULL DEFAULT 0,
			status TEXT NOT NULL,
			attempts INT NOT NULL DEFAULT 0,
			lease_owner TEXT,
			leased_until TIMESTAMPTZ,
			contracts_synced INT NOT NULL DEFAULT 0,
			last_error TEXT,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMPTZ,
			UNIQUE (run_id, sync_from, sync_to)
		);
		CREATE TABLE archival_contract_sync_tasks (
			id BIGSERIAL PRIMARY KEY,
			fin_year INT NOT NULL UNIQUE,
			cursor_after BIGINT NOT NULL DEFAULT 0,
			status TEXT NOT NULL,
			attempts INT NOT NULL DEFAULT 0,
			lease_owner TEXT,
			leased_until TIMESTAMPTZ,
			contracts_synced INT NOT NULL DEFAULT 0,
			last_error TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMPTZ
		);
		CREATE TABLE tender_participant_sync_queue (
			trd_buy_id BIGINT PRIMARY KEY,
			source_updated_at TIMESTAMPTZ,
			status TEXT NOT NULL,
			attempts INT NOT NULL DEFAULT 0,
			lease_owner TEXT,
			leased_until TIMESTAMPTZ,
			last_error TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMPTZ
		);
		CREATE INDEX idx_tender_participant_sync_queue_claim
			ON tender_participant_sync_queue (status, leased_until, trd_buy_id)
			WHERE status IN ('pending', 'error', 'running');
		CREATE INDEX idx_tender_participant_sync_pending_claim
			ON tender_participant_sync_queue (trd_buy_id)
			INCLUDE (leased_until)
			WHERE status = 'pending';
		CREATE INDEX idx_tender_participant_sync_error_claim
			ON tender_participant_sync_queue (trd_buy_id)
			INCLUDE (leased_until)
			WHERE status = 'error';
		CREATE INDEX idx_tender_participant_sync_running_claim
			ON tender_participant_sync_queue (trd_buy_id)
			INCLUDE (leased_until)
			WHERE status = 'running';
		CREATE FUNCTION sync_pipeline_claim_barrier(lock_key BIGINT)
		RETURNS BOOLEAN
		LANGUAGE plpgsql
		VOLATILE
		AS $$
		BEGIN
			PERFORM pg_advisory_xact_lock(lock_key);
			RETURN TRUE;
		END
		$$`)
	if err != nil {
		t.Fatalf("create sync pipeline integration schema: %v", err)
	}
}

func assertClaimIndexCount(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	want int,
) {
	t.Helper()
	var got int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM pg_indexes
		WHERE schemaname = current_schema()
			AND indexname IN (
				'idx_tender_participant_sync_queue_claim',
				'idx_tender_participant_sync_pending_claim',
				'idx_tender_participant_sync_error_claim',
				'idx_tender_participant_sync_running_claim'
			)`).Scan(&got); err != nil {
		t.Fatalf("count tender claim indexes: %v", err)
	}
	if got != want {
		t.Fatalf("tender claim index count = %d, want %d", got, want)
	}
}

func assertFullClaimPlanUsesIndexes(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	indexNames []string,
) {
	t.Helper()
	const query = `
		EXPLAIN (FORMAT JSON)
		WITH pending_candidates AS NOT MATERIALIZED (
			SELECT trd_buy_id
			FROM tender_participant_sync_queue q
			WHERE q.status = 'pending'
			ORDER BY trd_buy_id
		),
		error_candidates AS NOT MATERIALIZED (
			SELECT trd_buy_id
			FROM tender_participant_sync_queue q
			WHERE q.status = 'error'
				AND (q.leased_until IS NULL OR q.leased_until < NOW())
			ORDER BY trd_buy_id
		),
		running_candidates AS NOT MATERIALIZED (
			SELECT trd_buy_id
			FROM tender_participant_sync_queue q
			WHERE q.status = 'running'
				AND q.leased_until < NOW()
			ORDER BY trd_buy_id
		),
		candidates AS NOT MATERIALIZED (
			SELECT trd_buy_id FROM pending_candidates
			UNION ALL
			SELECT trd_buy_id FROM error_candidates
			UNION ALL
			SELECT trd_buy_id FROM running_candidates
		),
		picked AS (
			SELECT q.trd_buy_id
			FROM tender_participant_sync_queue q
			INNER JOIN candidates ON candidates.trd_buy_id = q.trd_buy_id
			WHERE q.status = 'pending'
				OR (q.status = 'error' AND (q.leased_until IS NULL OR q.leased_until < NOW()))
				OR (q.status = 'running' AND q.leased_until < NOW())
			ORDER BY q.trd_buy_id
			LIMIT 10
			FOR UPDATE OF q SKIP LOCKED
		)
		UPDATE tender_participant_sync_queue q
		SET status = 'running',
			attempts = q.attempts + 1,
			lease_owner = 'plan-owner',
			leased_until = NOW() + make_interval(secs => 900),
			updated_at = NOW()
		FROM picked
		WHERE q.trd_buy_id = picked.trd_buy_id`
	var planJSON string
	if err := pool.QueryRow(ctx, query).Scan(&planJSON); err != nil {
		t.Fatalf("explain full tender participant claim: %v", err)
	}
	for _, indexName := range indexNames {
		if !strings.Contains(planJSON, indexName) {
			t.Fatalf("full claim plan does not use %s: %s", indexName, planJSON)
		}
	}
	if strings.Contains(planJSON, "idx_tender_participant_sync_queue_claim") {
		t.Fatalf("full claim plan still depends on superseded composite claim index: %s", planJSON)
	}
}

func runBarrierClaim(
	ctx context.Context,
	conn *pgxpool.Conn,
	owner string,
	barrierKey int64,
) ([]int64, error) {
	const query = `
		WITH pending_candidates AS MATERIALIZED (
			SELECT trd_buy_id
			FROM tender_participant_sync_queue q
			WHERE q.status = 'pending'
			ORDER BY trd_buy_id
		),
		claim_barrier AS MATERIALIZED (
			SELECT sync_pipeline_claim_barrier($4) AS ready
			FROM pending_candidates
			LIMIT 1
		),
		candidates AS MATERIALIZED (
			SELECT pending_candidates.trd_buy_id
			FROM pending_candidates
			CROSS JOIN claim_barrier
			WHERE claim_barrier.ready
		),
		picked AS (
			SELECT q.trd_buy_id
			FROM tender_participant_sync_queue q
			INNER JOIN candidates ON candidates.trd_buy_id = q.trd_buy_id
			WHERE q.status = 'pending'
				OR (q.status = 'error' AND (q.leased_until IS NULL OR q.leased_until < NOW()))
				OR (q.status = 'running' AND q.leased_until < NOW())
			ORDER BY q.trd_buy_id
			LIMIT 1
			FOR UPDATE OF q SKIP LOCKED
		)
		UPDATE tender_participant_sync_queue q
		SET status = $1,
			attempts = q.attempts + 1,
			lease_owner = $2,
			leased_until = NOW() + make_interval(secs => $3::int),
			updated_at = NOW()
		FROM picked
		WHERE q.trd_buy_id = picked.trd_buy_id
		RETURNING q.trd_buy_id`
	rows, err := conn.Query(ctx, query, statusRunning, owner, int32(900), barrierKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func waitForAdvisoryLockWait(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	backendPID int32,
) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var waiting bool
		if err := pool.QueryRow(ctx, `
			SELECT COALESCE(wait_event_type = 'Lock' AND wait_event = 'advisory', FALSE)
			FROM pg_stat_activity
			WHERE pid = $1`, backendPID).Scan(&waiting); err != nil {
			t.Fatalf("read claimant wait event: %v", err)
		}
		if waiting {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("claimant did not reach the post-discovery advisory barrier")
}
