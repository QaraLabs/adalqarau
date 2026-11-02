package jobs

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	scheduledrunrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
	"github.com/riverqueue/river/rivertype"
)

// integrationDSN names a PostgreSQL 18 database with every migration applied.
const integrationDSN = "ADALQARAU_JOB_ENGINE_INTEGRATION_DSN"

type testJobConfig struct{ attempts int }

func (testJobConfig) IsEnabled() bool         { return true }
func (testJobConfig) GetSchedule() string     { return "" }
func (testJobConfig) GetTimeout() string      { return "1m" }
func (c testJobConfig) GetRetryAttempts() int { return c.attempts }

// testCatalog is a mutable job catalog; each subtest registers its handlers.
type testCatalog struct {
	mu   sync.Mutex
	jobs map[string]cronjobs.Job
}

func (c *testCatalog) set(job cronjobs.Job) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if job.Queue == "" {
		job.Queue = cronjobs.QueueMaintenance
	}
	job.Config = testJobConfig{attempts: 3}
	c.jobs[job.Name] = job
}

func (c *testCatalog) find(name string) (cronjobs.Job, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	job, ok := c.jobs[name]
	if !ok {
		return cronjobs.Job{}, errors.New("unknown job " + name)
	}
	return job, nil
}

type engineFixture struct {
	riverSchema string
	client      *river.Client[pgx.Tx]
	stopping    atomic.Bool
	pool        *pgxpool.Pool
	runs        *scheduledrunrepo.Repository
	dispatcher  *dispatcher
	catalog     *testCatalog
	settled     chan string
}

func TestJobEngineOnPostgres(t *testing.T) {
	dsn := os.Getenv(integrationDSN)
	if dsn == "" {
		t.Skip(integrationDSN + " is not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	fixture := newEngineFixture(ctx, t, dsn)

	t.Run("a pending run is dispatched, executed, and completed", func(t *testing.T) {
		var calls atomic.Int32
		var occurrence atomic.Value
		fixture.catalog.set(cronjobs.Job{Name: "simple", Handler: func(_ context.Context, _ *config.Config, deps cronjobs.Dependencies) error {
			calls.Add(1)
			occurrence.Store(deps.ScheduledAt)
			return nil
		}})
		scheduledAt := time.Date(2026, 10, 1, 7, 15, 0, 0, time.UTC)
		id := fixture.enqueue(ctx, t, "simple", scheduledAt, 3)
		fixture.dispatch(ctx, t)
		fixture.waitStatus(ctx, t, id, "completed")
		if calls.Load() != 1 {
			t.Fatalf("handler calls = %d, want 1", calls.Load())
		}
		if got, ok := occurrence.Load().(time.Time); !ok || !got.Equal(scheduledAt) {
			t.Fatalf("handler occurrence = %v, want %s", occurrence.Load(), scheduledAt)
		}
		// A second round must not bind the finished run again.
		if dispatched := fixture.dispatch(ctx, t); dispatched != 0 {
			t.Fatalf("finished run dispatched again: %d", dispatched)
		}
	})

	t.Run("a failing run retries and then fails terminally", func(t *testing.T) {
		var calls atomic.Int32
		fixture.catalog.set(cronjobs.Job{Name: "flaky", Handler: func(context.Context, *config.Config, cronjobs.Dependencies) error {
			calls.Add(1)
			return errors.New("boom")
		}})
		id := fixture.enqueue(ctx, t, "flaky", time.Now(), 2)
		fixture.dispatch(ctx, t)
		fixture.waitStatus(ctx, t, id, "failed")
		var attempts int
		var lastError string
		if err := fixture.pool.QueryRow(ctx,
			`SELECT attempts, last_error FROM scheduled_runs WHERE id = $1`, id).Scan(&attempts, &lastError); err != nil {
			t.Fatal(err)
		}
		if calls.Load() != 2 || attempts != 2 || lastError != "boom" {
			t.Fatalf("calls=%d attempts=%d error=%q, want 2/2/boom", calls.Load(), attempts, lastError)
		}
	})

	t.Run("a request the source rejects is not retried", func(t *testing.T) {
		var calls atomic.Int32
		fixture.catalog.set(cronjobs.Job{Name: "rejected", Handler: func(context.Context, *config.Config, cronjobs.Dependencies) error {
			calls.Add(1)
			return contractservice.NewProcurementError(errors.New("graphql validation"), false, 0, false)
		}})
		id := fixture.enqueue(ctx, t, "rejected", time.Now(), 3)
		fixture.dispatch(ctx, t)
		fixture.waitStatus(ctx, t, id, "failed")
		if calls.Load() != 1 {
			t.Fatalf("handler calls = %d, want 1", calls.Load())
		}
	})

	t.Run("a job runs one occurrence at a time", func(t *testing.T) {
		var running, peak atomic.Int32
		release := make(chan struct{})
		fixture.catalog.set(cronjobs.Job{Name: "exclusive", Queue: cronjobs.QueueAnalysis, Handler: func(context.Context, *config.Config, cronjobs.Dependencies) error {
			now := running.Add(1)
			for {
				seen := peak.Load()
				if now <= seen || peak.CompareAndSwap(seen, now) {
					break
				}
			}
			<-release
			running.Add(-1)
			return nil
		}})
		first := fixture.enqueue(ctx, t, "exclusive", time.Now(), 3)
		second := fixture.enqueue(ctx, t, "exclusive", time.Now().Add(time.Minute), 3)
		fixture.dispatch(ctx, t)
		fixture.waitRunning(ctx, t, "exclusive", 1)
		// Give the second job time to be fetched and turned away.
		time.Sleep(500 * time.Millisecond)
		close(release)
		fixture.waitStatus(ctx, t, first, "completed")
		fixture.waitStatus(ctx, t, second, "completed")
		if peak.Load() != 1 {
			t.Fatalf("concurrent occurrences = %d, want 1", peak.Load())
		}
	})

	t.Run("a run whose worker died is handed to a new job", func(t *testing.T) {
		var calls atomic.Int32
		fixture.catalog.set(cronjobs.Job{Name: "orphan", Handler: func(context.Context, *config.Config, cronjobs.Dependencies) error {
			calls.Add(1)
			return nil
		}})
		id := fixture.enqueue(ctx, t, "orphan", time.Now(), 3)
		if _, err := fixture.pool.Exec(ctx, `
			UPDATE scheduled_runs
			SET status = 'running', attempts = 1, river_job_id = 987654321,
				heartbeat_at = NOW() - INTERVAL '10 minutes'
			WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
		if err := fixture.dispatcher.round(ctx, false); err != nil {
			t.Fatal(err)
		}
		fixture.waitStatus(ctx, t, id, "completed")
		if calls.Load() != 1 {
			t.Fatalf("handler calls = %d, want 1", calls.Load())
		}
	})

	t.Run("pipeline steps wait for their dependencies and skip unchanged inputs", func(t *testing.T) {
		var order []string
		var orderMu sync.Mutex
		record := func(name string) cronjobs.Handler {
			return func(context.Context, *config.Config, cronjobs.Dependencies) error {
				orderMu.Lock()
				order = append(order, name)
				orderMu.Unlock()
				return nil
			}
		}
		fixture.catalog.set(cronjobs.Job{Name: "indicator", Queue: cronjobs.QueueAnalysis,
			Nightly: &cronjobs.NightlyStep{SkipUnchanged: true}, Handler: record("indicator")})
		fixture.catalog.set(cronjobs.Job{Name: "scoring", Queue: cronjobs.QueueAnalysis,
			Nightly: &cronjobs.NightlyStep{After: []string{"indicator"}}, Handler: record("scoring")})
		steps := []scheduledrunrepo.AnalysisStep{
			{JobName: "scoring", MaxAttempts: 1, DependsOn: []string{"indicator"}},
			{JobName: "indicator", MaxAttempts: 1},
		}

		runNight := func(night time.Time) (indicatorStatus string) {
			t.Helper()
			orderMu.Lock()
			order = nil
			orderMu.Unlock()
			created, err := fixture.runs.StartAnalysisRun(ctx, night, steps)
			if err != nil || !created {
				t.Fatalf("start analysis run = %v, %v", created, err)
			}
			if dispatched := fixture.dispatch(ctx, t); dispatched != 1 {
				t.Fatalf("first round dispatched %d steps, want only the indicator", dispatched)
			}
			deadline := time.Now().Add(30 * time.Second)
			for {
				var status string
				if err = fixture.pool.QueryRow(ctx,
					`SELECT status FROM analysis_runs WHERE scheduled_at = $1`, night).Scan(&status); err != nil {
					t.Fatal(err)
				}
				if status == "completed" {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("analysis run status = %s, want completed", status)
				}
				// The worker wakes the dispatcher itself in production.
				fixture.dispatch(ctx, t)
				time.Sleep(100 * time.Millisecond)
			}
			if err = fixture.pool.QueryRow(ctx,
				`SELECT status FROM scheduled_runs WHERE job_name = 'indicator' AND scheduled_at = $1`,
				night).Scan(&indicatorStatus); err != nil {
				t.Fatal(err)
			}
			return indicatorStatus
		}

		first := time.Date(2026, 10, 5, 18, 0, 0, 0, time.UTC)
		if status := runNight(first); status != "completed" {
			t.Fatalf("first night indicator = %s, want completed", status)
		}
		orderMu.Lock()
		firstOrder := strings.Join(order, ",")
		orderMu.Unlock()
		if firstOrder != "indicator,scoring" {
			t.Fatalf("step order = %q, want indicator,scoring", firstOrder)
		}

		// Same ISO week, nothing ingested: the stateless step is skipped while
		// the stateful one still runs.
		if status := runNight(first.Add(24 * time.Hour)); status != "skipped" {
			t.Fatalf("second night indicator = %s, want skipped", status)
		}
		orderMu.Lock()
		secondOrder := strings.Join(order, ",")
		orderMu.Unlock()
		if secondOrder != "scoring" {
			t.Fatalf("second night ran %q, want only scoring", secondOrder)
		}

		if err := fixture.runs.BumpIngestionGeneration(ctx); err != nil {
			t.Fatal(err)
		}
		if status := runNight(first.Add(48 * time.Hour)); status != "completed" {
			t.Fatalf("indicator after ingestion = %s, want completed", status)
		}
	})

	t.Run("an analysis run nobody closed is closed by the dispatcher", func(t *testing.T) {
		night := time.Date(2026, 11, 2, 18, 0, 0, 0, time.UTC)
		// A night without steps never has a last step to close it.
		if created, err := fixture.runs.StartAnalysisRun(ctx, night, nil); err != nil || !created {
			t.Fatalf("start analysis run = %v, %v", created, err)
		}
		if err := fixture.dispatcher.round(ctx, true); err != nil {
			t.Fatal(err)
		}
		var status string
		if err := fixture.pool.QueryRow(ctx,
			`SELECT status FROM analysis_runs WHERE scheduled_at = $1`, night).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != "completed" {
			t.Fatalf("stepless analysis run status = %s, want completed", status)
		}
	})

	t.Run("a job that only just started is not mistaken for a dead binding", func(t *testing.T) {
		started, release := make(chan struct{}), make(chan struct{})
		var cancelled atomic.Bool
		fixture.catalog.set(cronjobs.Job{Name: "starting", Handler: func(ctx context.Context, _ *config.Config, _ cronjobs.Dependencies) error {
			close(started)
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				cancelled.Store(true)
				return ctx.Err()
			}
		}})
		id := fixture.enqueue(ctx, t, "starting", time.Now(), 1)
		fixture.dispatch(ctx, t)
		<-started
		// Recreate the instant between River fetching the job and the worker
		// marking the run as running, for a run that waited a long time.
		if _, err := fixture.pool.Exec(ctx, `
			UPDATE scheduled_runs SET status = 'pending', available_at = NOW() - INTERVAL '1 hour'
			WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
		if err := fixture.dispatcher.releaseStaleBound(ctx); err != nil {
			t.Fatal(err)
		}
		var bound bool
		if err := fixture.pool.QueryRow(ctx,
			`SELECT river_job_id IS NOT NULL FROM scheduled_runs WHERE id = $1`, id).Scan(&bound); err != nil {
			t.Fatal(err)
		}
		if !bound || cancelled.Load() {
			t.Fatalf("freshly started job was treated as dead: bound=%v cancelled=%v", bound, cancelled.Load())
		}

		// The same job "running" for a long time without the run being
		// marked running did lose its worker.
		if _, err := fixture.pool.Exec(ctx, `UPDATE `+pgx.Identifier{fixture.riverSchema, "river_job"}.Sanitize()+`
			SET attempted_at = NOW() - INTERVAL '1 hour'
			WHERE id = (SELECT river_job_id FROM scheduled_runs WHERE id = $1)`, id); err != nil {
			t.Fatal(err)
		}
		if err := fixture.dispatcher.releaseStaleBound(ctx); err != nil {
			t.Fatal(err)
		}
		if err := fixture.pool.QueryRow(ctx,
			`SELECT river_job_id IS NOT NULL FROM scheduled_runs WHERE id = $1`, id).Scan(&bound); err != nil {
			t.Fatal(err)
		}
		if bound {
			t.Fatal("run stayed bound to a job that lost its worker")
		}
		close(release)
		if _, err := fixture.pool.Exec(ctx, `DELETE FROM scheduled_runs WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("a drain left running by a crash does not block later sweeps", func(t *testing.T) {
		inserter, err := river.NewClient(riverpgxv5.New(fixture.pool), &river.Config{Schema: fixture.riverSchema})
		if err != nil {
			t.Fatal(err)
		}
		crashed := DrainArgs{Queue: DrainContractChunks, Slot: 100}
		first, err := inserter.Insert(ctx, crashed, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = fixture.pool.Exec(ctx, `UPDATE `+pgx.Identifier{fixture.riverSchema, "river_job"}.Sanitize()+`
			SET state = 'running', attempted_at = NOW() WHERE id = $1`, first.Job.ID); err != nil {
			t.Fatal(err)
		}
		sameSlot, err := inserter.Insert(ctx, crashed, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !sameSlot.UniqueSkippedAsDuplicate {
			t.Fatal("a second sweep in the same slot was not collapsed")
		}
		nextSlot, err := inserter.Insert(ctx, DrainArgs{Queue: DrainContractChunks, Slot: 101}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if nextSlot.UniqueSkippedAsDuplicate {
			t.Fatal("the next slot's sweep was blocked by the crashed drain")
		}
	})

	t.Run("a run interrupted by shutdown keeps its attempt and resumes", func(t *testing.T) {
		testShutdownKeepsTheAttempt(ctx, t, fixture)
	})
}

// The shutdown case stops the River client, so it must stay the last subtest.
func testShutdownKeepsTheAttempt(ctx context.Context, t *testing.T, fixture *engineFixture) {
	started := make(chan struct{})
	fixture.catalog.set(cronjobs.Job{Name: "interrupted", Handler: func(ctx context.Context, _ *config.Config, _ cronjobs.Dependencies) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}})
	id := fixture.enqueue(ctx, t, "interrupted", time.Now(), 2)
	fixture.dispatch(ctx, t)
	select {
	case <-started:
	case <-time.After(20 * time.Second):
		t.Fatal("handler did not start")
	}

	fixture.stopping.Store(true)
	stopCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if err := fixture.client.StopAndCancel(stopCtx); err != nil {
		t.Fatal(err)
	}

	var status string
	var attempts int
	var riverJobID int64
	if err := fixture.pool.QueryRow(ctx,
		`SELECT status, attempts, river_job_id FROM scheduled_runs WHERE id = $1`, id).Scan(&status, &attempts, &riverJobID); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || attempts != 0 {
		t.Fatalf("interrupted run = %s with %d attempts spent, want pending with 0", status, attempts)
	}
	job, err := fixture.client.JobGet(ctx, riverJobID)
	if err != nil {
		t.Fatal(err)
	}
	// River must still intend to run the job after the restart.
	if job.State != rivertype.JobStateScheduled && job.State != rivertype.JobStateAvailable {
		t.Fatalf("River job state after shutdown = %s, want scheduled or available", job.State)
	}
}

func newEngineFixture(ctx context.Context, t *testing.T, dsn string) *engineFixture {
	t.Helper()
	adminPool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(adminPool.Close)

	// River limits schema names to 46 characters.
	suffix := strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	schema, riverSchema := "job_engine_"+suffix, "job_river_"+suffix
	for _, name := range []string{schema, riverSchema} {
		if _, err = adminPool.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{name}.Sanitize()); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		for _, name := range []string{schema, riverSchema} {
			_, _ = adminPool.Exec(context.Background(),
				"DROP SCHEMA IF EXISTS "+pgx.Identifier{name}.Sanitize()+" CASCADE")
		}
	})

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	poolConfig.MaxConns = 12
	// Production pools use the simple protocol; River must work with it.
	poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	poolConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, connectErr := conn.Exec(ctx, "SET search_path TO "+pgx.Identifier{schema}.Sanitize())
		return connectErr
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	if _, err = pool.Exec(ctx, engineTestSchema); err != nil {
		t.Fatal(err)
	}
	migrator, err := rivermigrate.New(riverpgxv5.New(pool), &rivermigrate.Config{Schema: riverSchema})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		t.Fatal(err)
	}

	fixture := &engineFixture{
		pool:    pool,
		runs:    scheduledrunrepo.New(db.New(pool)),
		catalog: &testCatalog{jobs: make(map[string]cronjobs.Job)},
		settled: make(chan string, 64),
	}
	var analysisMu sync.Mutex
	workers := river.NewWorkers()
	river.AddWorker(workers, &runWorker{
		logger:     slog.New(slog.DiscardHandler),
		cfg:        &config.Config{},
		find:       fixture.catalog.find,
		runs:       fixture.runs,
		instanceID: "test-worker",
		dependencies: func(string) cronjobs.Dependencies {
			return cronjobs.Dependencies{Logger: slog.New(slog.DiscardHandler), Queries: db.New(pool), TxSource: pool, Pool: pool}
		},
		backoff:        func(string, int) time.Duration { return 50 * time.Millisecond },
		busyDelay:      200 * time.Millisecond,
		heartbeatEvery: time.Second,
		stopping:       fixture.stopping.Load,
		settled: func(ctx context.Context, run scheduledrunrepo.Run, _ string, _ error) {
			if run.AnalysisRunID == 0 {
				return
			}
			analysisMu.Lock()
			defer analysisMu.Unlock()
			if _, _, finishErr := fixture.runs.FinishAnalysisRunIfDone(ctx, run.AnalysisRunID); finishErr != nil {
				t.Errorf("finish analysis run: %v", finishErr)
			}
		},
	})
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Schema: riverSchema,
		Queues: map[string]river.QueueConfig{
			cronjobs.QueueAnalysis:    {MaxWorkers: 2},
			cronjobs.QueueMaintenance: {MaxWorkers: 2},
		},
		Workers:    workers,
		JobTimeout: time.Minute,
		TestOnly:   true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stopCtx, stopCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer stopCancel()
		_ = client.StopAndCancel(stopCtx)
	})
	fixture.client = client
	fixture.riverSchema = riverSchema
	fixture.dispatcher = &dispatcher{
		logger:    slog.New(slog.DiscardHandler),
		find:      fixture.catalog.find,
		pool:      pool,
		runs:      fixture.runs,
		runsForTx: func(tx pgx.Tx) *scheduledrunrepo.Repository { return scheduledrunrepo.New(db.New(tx)) },
		jobs:      client,
		wake:      make(chan struct{}, 1),
		orphaned:  func(context.Context, scheduledrunrepo.Orphan) {},
		closeAnalysisRun: func(ctx context.Context, id int64) {
			if _, _, finishErr := fixture.runs.FinishAnalysisRunIfDone(ctx, id); finishErr != nil {
				t.Errorf("close analysis run: %v", finishErr)
			}
		},
	}
	return fixture
}

func (f *engineFixture) enqueue(ctx context.Context, t *testing.T, job string, scheduledAt time.Time, maxAttempts int) int64 {
	t.Helper()
	if err := f.runs.Enqueue(ctx, job, scheduledAt, maxAttempts); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := f.pool.QueryRow(ctx,
		`SELECT id FROM scheduled_runs WHERE job_name = $1 ORDER BY id DESC LIMIT 1`, job).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (f *engineFixture) dispatch(ctx context.Context, t *testing.T) int {
	t.Helper()
	dispatched, err := f.dispatcher.dispatch(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return dispatched
}

func (f *engineFixture) waitStatus(ctx context.Context, t *testing.T, id int64, want string) {
	t.Helper()
	deadline := time.Now().Add(45 * time.Second)
	var status string
	for time.Now().Before(deadline) {
		if err := f.pool.QueryRow(ctx, `SELECT status FROM scheduled_runs WHERE id = $1`, id).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status == want {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("run %d status = %s, want %s", id, status, want)
}

func (f *engineFixture) waitRunning(ctx context.Context, t *testing.T, job string, want int) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	var running int
	for time.Now().Before(deadline) {
		if err := f.pool.QueryRow(ctx,
			`SELECT COUNT(*) FROM scheduled_runs WHERE job_name = $1 AND status = 'running'`, job).Scan(&running); err != nil {
			t.Fatal(err)
		}
		if running == want {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("running occurrences of %s = %d, want %d", job, running, want)
}

const engineTestSchema = `
CREATE TABLE analysis_runs (
	id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	scheduled_at TIMESTAMPTZ NOT NULL UNIQUE,
	status TEXT NOT NULL DEFAULT 'running',
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	finished_at TIMESTAMPTZ
);
CREATE TABLE ingestion_generation (
	singleton BOOLEAN PRIMARY KEY DEFAULT TRUE,
	generation BIGINT NOT NULL DEFAULT 0,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
INSERT INTO ingestion_generation (singleton) VALUES (TRUE);
CREATE TABLE service_config (key TEXT PRIMARY KEY, value TEXT NOT NULL);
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
	river_job_id BIGINT,
	analysis_run_id BIGINT REFERENCES analysis_runs (id),
	depends_on TEXT[] NOT NULL DEFAULT '{}',
	input_fingerprint TEXT,
	UNIQUE (job_name, scheduled_at),
	CHECK (status IN ('pending', 'running', 'completed', 'failed', 'skipped')),
	CHECK (attempts >= 0 AND max_attempts > 0 AND attempts <= max_attempts)
);
CREATE UNIQUE INDEX scheduled_runs_one_running_per_job_key
	ON scheduled_runs (job_name) WHERE status = 'running';
CREATE UNIQUE INDEX scheduled_runs_river_job_key
	ON scheduled_runs (river_job_id) WHERE river_job_id IS NOT NULL;
`
