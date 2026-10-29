package jobs

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gopkg.in/yaml.v3"
)

type recordingNotifier struct {
	mu       sync.Mutex
	messages []string
}

func (n *recordingNotifier) Notify(_ context.Context, text string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.messages = append(n.messages, text)
	return nil
}

// TestJobEngineServesMigratedDatabase runs the engine as the runtime does, on
// the real schema and the real job catalog, with the tables empty. It proves
// the wiring end to end: definitions are stored, sweeps and wake-ups reach the
// drains, a manual run executes, and a whole nightly pipeline orders its steps.
func TestJobEngineServesMigratedDatabase(t *testing.T) {
	dsn := os.Getenv(integrationDSN)
	if dsn == "" {
		t.Skip(integrationDSN + " is not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Minute)
	defer cancel()

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	poolConfig.MaxConns = 16
	poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err = pool.Exec(ctx, `
		TRUNCATE scheduled_runs, analysis_runs;
		DELETE FROM cron_jobs;
		DELETE FROM operational_process_heartbeats;
		DELETE FROM river.river_job`); err != nil {
		t.Fatalf("reset job state (are all migrations applied?): %v", err)
	}

	cfg := repositoryConfig(t)
	cfg.Cron.Scheduler.GracefulShutdownTimeout = "5s"
	// Any step that reaches for the procurement source fails fast.
	cfg.Api.BaseUrl = "http://127.0.0.1:1"
	// The engine is exercised over the whole catalog, including the jobs
	// production has switched off.
	enableEveryJob(&cfg.Cron.Jobs)
	// The file is read without environment expansion, so the literal
	// placeholders would otherwise read as a configured Argus.
	cfg.Argus = config.ConfigArgus{}

	drained := make(map[string]*atomic.Int32)
	countDrain := func(name string) drainFunc {
		counter := new(atomic.Int32)
		drained[name] = counter
		return func(context.Context) (int, error) {
			counter.Add(1)
			return 0, nil
		}
	}
	drainCalls := func(name string) int32 { return drained[name].Load() }
	drains := map[string]drainFunc{
		DrainContractChunks:     countDrain(DrainContractChunks),
		DrainArchivalTasks:      countDrain(DrainArchivalTasks),
		DrainTenderParticipants: countDrain(DrainTenderParticipants),
		DrainUnloads:            countDrain(DrainUnloads),
	}

	serveCtx, stopServing := context.WithCancel(ctx)
	served := make(chan error, 1)
	go func() {
		served <- serve(serveCtx, cfg, pool, pool, "test-engine", &recordingNotifier{}, drains)
	}()
	stopped := false
	defer func() {
		if !stopped {
			stopServing()
			<-served
		}
	}()

	eventually(ctx, t, 20*time.Second, "engine heartbeat", func() bool {
		var fresh int
		_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM operational_process_heartbeats
			WHERE process_name = $1 AND heartbeat_at > NOW() - INTERVAL '1 minute'`, ProcessName).Scan(&fresh)
		return fresh == 1
	})

	t.Run("every job definition is stored and pipeline steps follow the pipeline", func(t *testing.T) {
		var total, enabled int
		if err = pool.QueryRow(ctx,
			`SELECT COUNT(*), COUNT(*) FILTER (WHERE enabled) FROM cron_jobs`).Scan(&total, &enabled); err != nil {
			t.Fatal(err)
		}
		if want := len(cronjobs.All(cfg)); total != want || enabled != want {
			t.Fatalf("stored jobs = %d (%d enabled), want %d enabled", total, enabled, want)
		}
		var stepsOffSchedule int
		if err = pool.QueryRow(ctx, `
			SELECT COUNT(*) FROM cron_jobs step
			JOIN cron_jobs pipeline ON pipeline.job_name = $1
			WHERE step.job_name = ANY($2::text[])
				AND (step.schedule, step.next_run_at) IS DISTINCT FROM (pipeline.schedule, pipeline.next_run_at)`,
			cronjobs.NightlyAnalysisJob,
			[]string{"process_suspicious_contracts", "process_repeated_need", "collect_enstru_prices", "maintain_analysis_tables"},
		).Scan(&stepsOffSchedule); err != nil {
			t.Fatal(err)
		}
		if stepsOffSchedule != 0 {
			t.Fatalf("%d pipeline steps do not share the pipeline's next occurrence", stepsOffSchedule)
		}
	})

	t.Run("sweeps and wake-ups reach the drains", func(t *testing.T) {
		for name := range drains {
			eventually(ctx, t, 20*time.Second, "start-up sweep of "+name, func() bool { return drainCalls(name) >= 1 })
		}
		waker, wakerErr := NewWaker(pool)
		if wakerErr != nil {
			t.Fatal(wakerErr)
		}
		before := drainCalls(DrainUnloads)
		if err = waker.WakeUnloads(ctx); err != nil {
			t.Fatal(err)
		}
		eventually(ctx, t, 20*time.Second, "unload wake-up", func() bool { return drainCalls(DrainUnloads) > before })
	})

	queries := db.New(pool)
	t.Run("a manual run from the admin API executes", func(t *testing.T) {
		run, runErr := queries.RunAdminCronJob(ctx, "monitor_operations")
		if runErr != nil {
			t.Fatal(runErr)
		}
		eventually(ctx, t, 30*time.Second, "manual run", func() bool { return runStatus(ctx, t, pool, run.ID) == "completed" })
	})

	t.Run("the nightly pipeline runs every step in dependency order", func(t *testing.T) {
		trigger, triggerErr := queries.RunAdminCronJob(ctx, cronjobs.NightlyAnalysisJob)
		if triggerErr != nil {
			t.Fatal(triggerErr)
		}
		eventually(ctx, t, 3*time.Minute, "nightly analysis", func() bool {
			var open int
			_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM analysis_runs WHERE status = 'running'`).Scan(&open)
			return runStatus(ctx, t, pool, trigger.ID) == "completed" && open == 0
		})

		rows, queryErr := pool.Query(ctx, `
			SELECT job_name, status, COALESCE(last_error, '') FROM scheduled_runs
			WHERE analysis_run_id IS NOT NULL ORDER BY started_at, id`)
		if queryErr != nil {
			t.Fatal(queryErr)
		}
		defer rows.Close()
		steps := 0
		for rows.Next() {
			var name, status, lastError string
			if err = rows.Scan(&name, &status, &lastError); err != nil {
				t.Fatal(err)
			}
			steps++
			// The source is unreachable here, so only its step may fail.
			if status != "completed" && name != "collect_enstru_prices" {
				t.Errorf("step %s ended %s: %s", name, status, lastError)
			}
		}
		if err = rows.Err(); err != nil {
			t.Fatal(err)
		}
		location, locationErr := time.LoadLocation(cfg.Cron.Scheduler.Timezone)
		if locationErr != nil {
			t.Fatal(locationErr)
		}
		if want := len(cronjobs.NightlySteps(cfg, trigger.ScheduledAt.Time.In(location).Weekday())); steps != want {
			t.Fatalf("pipeline ran %d steps, want %d", steps, want)
		}

		var scoringStartedEarly, maintenanceStartedEarly bool
		if err = pool.QueryRow(ctx, `
			SELECT
				(SELECT started_at FROM scheduled_runs WHERE job_name = 'process_suspicious_contracts' AND analysis_run_id IS NOT NULL)
					< (SELECT MAX(finished_at) FROM scheduled_runs
						WHERE analysis_run_id IS NOT NULL
							AND job_name NOT IN ('process_suspicious_contracts', 'maintain_analysis_tables', 'collect_enstru_prices')),
				(SELECT started_at FROM scheduled_runs WHERE job_name = 'maintain_analysis_tables' AND analysis_run_id IS NOT NULL)
					< (SELECT finished_at FROM scheduled_runs WHERE job_name = 'process_suspicious_contracts' AND analysis_run_id IS NOT NULL)`,
		).Scan(&scoringStartedEarly, &maintenanceStartedEarly); err != nil {
			t.Fatal(err)
		}
		if scoringStartedEarly {
			t.Error("scoring started before every indicator finished")
		}
		if maintenanceStartedEarly {
			t.Error("table maintenance started before scoring finished")
		}
	})

	t.Run("a second night with nothing ingested skips the stateless steps", func(t *testing.T) {
		// Occurrences are keyed by minute; a second manual start needs its own.
		if _, err = pool.Exec(ctx, `
			UPDATE analysis_runs SET scheduled_at = scheduled_at - INTERVAL '1 day';
			UPDATE scheduled_runs SET scheduled_at = scheduled_at - INTERVAL '1 day'
			WHERE analysis_run_id IS NOT NULL OR job_name = $1`, cronjobs.NightlyAnalysisJob); err != nil {
			t.Fatal(err)
		}
		trigger, triggerErr := queries.RunAdminCronJob(ctx, cronjobs.NightlyAnalysisJob)
		if triggerErr != nil {
			t.Fatal(triggerErr)
		}
		eventually(ctx, t, 3*time.Minute, "second nightly analysis", func() bool {
			var open int
			_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM analysis_runs WHERE status = 'running'`).Scan(&open)
			return runStatus(ctx, t, pool, trigger.ID) == "completed" && open == 0
		})
		var skipped, statefulSkipped int
		if err = pool.QueryRow(ctx, `
			SELECT COUNT(*) FILTER (WHERE status = 'skipped'),
				COUNT(*) FILTER (WHERE status = 'skipped' AND job_name IN
					('process_suspicious_contracts', 'process_joint_bidders', 'process_contract_fragmentation', 'maintain_analysis_tables'))
			FROM scheduled_runs
			WHERE analysis_run_id = (SELECT MAX(id) FROM analysis_runs)`).Scan(&skipped, &statefulSkipped); err != nil {
			t.Fatal(err)
		}
		// Same ISO week is not guaranteed across midnight on a Sunday, so the
		// exact count is not asserted, only the rule.
		if statefulSkipped != 0 {
			t.Errorf("%d steps that keep their own progress were skipped", statefulSkipped)
		}
		t.Logf("stateless steps skipped on the second night: %d", skipped)
	})

	stopServing()
	select {
	case err = <-served:
		stopped = true
		if err != nil {
			t.Fatalf("serve returned %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("engine did not stop within 30s of cancellation")
	}
}

func repositoryConfig(t *testing.T) *config.Config {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test file path")
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(filename), "../../../config/config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg config.Config
	if err = yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	return &cfg
}

// enableEveryJob turns on every job configuration in jobs.
func enableEveryJob(jobs *config.ConfigCronJobs) {
	for _, job := range reflect.ValueOf(jobs).Elem().Fields() {
		if enabled := job.FieldByName("Enabled"); enabled.IsValid() && enabled.Kind() == reflect.Bool {
			enabled.SetBool(true)
		}
	}
}

func runStatus(ctx context.Context, t *testing.T, pool *pgxpool.Pool, id int64) string {
	t.Helper()
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM scheduled_runs WHERE id = $1`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

func eventually(ctx context.Context, t *testing.T, within time.Duration, what string, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(within)
	for time.Now().Before(deadline) && ctx.Err() == nil {
		if check() {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}
