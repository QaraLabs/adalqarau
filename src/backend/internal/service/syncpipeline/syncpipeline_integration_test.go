package syncpipeline

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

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

	t.Run("archival ensure is concurrent and preserves existing cursor", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			INSERT INTO contracts (id, fin_year) VALUES (11, 2020), (21, 2021);
			INSERT INTO archival_contract_sync_tasks (fin_year, cursor_after, status)
			VALUES (2020, 777, 'completed')`); err != nil {
			t.Fatalf("seed archival fixtures: %v", err)
		}

		var wg sync.WaitGroup
		errCh := make(chan error, 8)
		for range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errCh <- queries.EnsureArchivalContractSyncTasks(
					ctx,
					db.EnsureArchivalContractSyncTasksParams{
						PendingStatus: statusPending,
						StartYear:     2020,
						EndYear:       2022,
					},
				)
			}()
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
		want := map[int]int64{2020: 777, 2021: 21, 2022: 0}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("archival tasks = %v, want %v", got, want)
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
			worker := worker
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
		sort.Slice(allIDs, func(i, j int) bool { return allIDs[i] < allIDs[j] })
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
			) SELECT id, 1, NOW() - INTERVAL '1 day', NOW(), 'running', 'expired-owner',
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
						Status: statusError, LastError: &errText, ID: 103,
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
						Status: statusError, RetryDelaySeconds: 600, LastError: &errText, TrdBuyID: 202,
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
			id BIGINT PRIMARY KEY,
			mode TEXT NOT NULL DEFAULT 'incremental',
			sync_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			sync_to TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			status TEXT NOT NULL DEFAULT 'running',
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMPTZ
		);
		CREATE TABLE cron_info (
			entity_type TEXT PRIMARY KEY,
			last_sync_time TIMESTAMPTZ
		);
		CREATE TABLE contract_sync_chunks (
			id BIGINT PRIMARY KEY,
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
			completed_at TIMESTAMPTZ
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
