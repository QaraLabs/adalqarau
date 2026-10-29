package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	goszakupadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/goszakup"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	tgadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegram"
	argusbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/argus"
	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	bootstrappostgres "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/postgres"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/telegramconfig"
	unloadexcelbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/unloadexcel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	scheduledrunrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	syncpipelinerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/syncpipeline"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	syncpipelineservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/syncpipeline"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	robfigcron "github.com/robfig/cron/v3"
)

const (
	// RiverSchema holds River's own tables, apart from the product schema.
	RiverSchema = "river"

	// ProcessName is the heartbeat name the readiness check expects.
	ProcessName              = "job_engine"
	processHeartbeatInterval = 30 * time.Second

	maxConnectionLifetime  = 30 * time.Minute
	maxConnectionIdleTime  = 5 * time.Minute
	databaseConnectTimeout = 10 * time.Second
	// Analysis steps are single long statements.
	analysisStatementTimeout = "190min"
	ingestStatementTimeout   = "170min"
	lockTimeout              = "10min"
	goszakupRequestTimeout   = 30 * time.Second

	// Connections kept for River's listener, the dispatcher, and heartbeats.
	reservedJobConns = 3
	// Headroom in the default pool size above what the lanes strictly need.
	spareConns = 3

	maintenanceWorkers = 2
	syncWorkers        = 3
	exportWorkers      = 1
)

// Run composes and serves the job engine until the context is canceled.
func Run(ctx context.Context) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	ctx = logger.InitLogger(ctx, cfg.IsLocal())

	analysisWorkers := max(cfg.Cron.Scheduler.AnalysisWorkers, 1)
	ingestWorkers := max(cfg.Cron.Scheduler.IngestWorkers, 1)

	// River, the run ledger, and the analysis and maintenance lanes share this
	// pool. A running step holds one connection for its whole statement, and
	// River's listener, the dispatcher, and heartbeats need their own: a
	// heartbeat that waits behind a step makes a healthy run look orphaned.
	jobConns := analysisWorkers + maintenanceWorkers + reservedJobConns
	pool, err := openPool(ctx, cfg, "CRON", int32(jobConns+spareConns), analysisStatementTimeout)
	if err != nil {
		return fmt.Errorf("setup job database: %w", err)
	}
	defer pool.Close()
	if err = requirePoolSize(pool, "CRON_DB_MAX_CONNS", jobConns); err != nil {
		return err
	}
	// Ingest and drains wait on the procurement source; their own pool keeps a
	// slow source from starving the ledger.
	ingestConns := ingestWorkers + syncWorkers + exportWorkers
	ingestPool, err := openPool(ctx, cfg, "SYNC", int32(ingestConns+spareConns), ingestStatementTimeout)
	if err != nil {
		return fmt.Errorf("setup ingest database: %w", err)
	}
	defer ingestPool.Close()
	if err = requirePoolSize(ingestPool, "SYNC_DB_MAX_CONNS", ingestConns); err != nil {
		return err
	}

	notifier, err := newNotifier(cfg)
	if err != nil {
		return err
	}
	instanceID := processInstanceID()
	drains, err := buildDrains(ctx, cfg, ingestPool, instanceID)
	if err != nil {
		return err
	}
	if err = serve(ctx, cfg, pool, ingestPool, instanceID, notifier, drains); err != nil {
		return fmt.Errorf("run job engine: %w", err)
	}
	return nil
}

// requirePoolSize rejects a pool too small for its lanes. The environment can
// override the computed size, and a larger lane setting must not silently run
// on a pool sized for the old one.
func requirePoolSize(pool *pgxpool.Pool, setting string, required int) error {
	if size := int(pool.Config().MaxConns); size < required {
		return fmt.Errorf("%s is %d but the configured job lanes need at least %d connections",
			setting, size, required)
	}
	return nil
}

func openPool(
	ctx context.Context,
	cfg *config.Config,
	prefix string,
	maxConns int32,
	statementTimeout string,
) (*pgxpool.Pool, error) {
	return bootstrappostgres.Open(ctx, cfg, bootstrappostgres.Profile{
		EnvironmentPrefix: prefix,
		MaxConns:          maxConns,
		MaxConnLifetime:   maxConnectionLifetime,
		MaxConnIdleTime:   maxConnectionIdleTime,
		ConnectTimeout:    databaseConnectTimeout,
		HealthCheckPeriod: time.Minute,
		StatementTimeout:  statementTimeout,
		LockTimeout:       lockTimeout,
		Ping:              true,
	})
}

type engine struct {
	cfg        *config.Config
	queries    *db.Queries
	runs       *scheduledrunrepo.Repository
	notifier   cronjobs.Notifier
	dispatcher *dispatcher
	client     *river.Client[pgx.Tx]
}

// serve runs the scheduler, the dispatcher, and the River client until the
// context is canceled, then waits for running jobs to stop.
func serve(
	ctx context.Context,
	cfg *config.Config,
	pool, ingestPool *pgxpool.Pool,
	instanceID string,
	notifier cronjobs.Notifier,
	drains map[string]drainFunc,
) error {
	location, err := time.LoadLocation(cfg.Cron.Scheduler.Timezone)
	if err != nil {
		return fmt.Errorf("load scheduler timezone: %w", err)
	}
	queries := db.New(pool)
	eng := &engine{
		cfg:      cfg,
		queries:  queries,
		runs:     scheduledrunrepo.New(queries),
		notifier: notifier,
	}

	workers := river.NewWorkers()
	find := func(name string) (cronjobs.Job, error) { return cronjobs.Find(cfg, name) }
	river.AddWorker(workers, &runWorker{
		cfg:            cfg,
		find:           find,
		runs:           eng.runs,
		instanceID:     instanceID,
		dependencies:   handlerDependencies(pool, ingestPool, instanceID, notifier),
		backoff:        retryBackoff,
		busyDelay:      defaultBusyDelay,
		heartbeatEvery: runHeartbeatInterval,
		stopping:       func() bool { return ctx.Err() != nil },
		settled:        eng.runSettled,
	})
	river.AddWorker(workers, &drainWorker{drains: drains, drained: eng.drained})

	eng.client, err = river.NewClient(riverpgxv5.New(pool), &river.Config{
		Schema: RiverSchema,
		Logger: slog.Default(),
		Queues: map[string]river.QueueConfig{
			cronjobs.QueueAnalysis:    {MaxWorkers: max(cfg.Cron.Scheduler.AnalysisWorkers, 1)},
			cronjobs.QueueIngest:      {MaxWorkers: max(cfg.Cron.Scheduler.IngestWorkers, 1)},
			cronjobs.QueueMaintenance: {MaxWorkers: maintenanceWorkers},
			QueueSync:                 {MaxWorkers: syncWorkers},
			QueueExport:               {MaxWorkers: exportWorkers},
		},
		Workers:      workers,
		PeriodicJobs: drainSweeps([]string{DrainContractChunks, DrainArchivalTasks, DrainTenderParticipants, DrainUnloads}),
		// Every worker sets its own timeout; this is the ceiling River derives
		// its stuck-job rescue from. Orphaned runs are recovered much sooner
		// by the dispatcher's heartbeat check.
		JobTimeout:      maxJobTimeout,
		SoftStopTimeout: gracefulShutdownTimeout(cfg),
	})
	if err != nil {
		return fmt.Errorf("create River client: %w", err)
	}

	eng.dispatcher = &dispatcher{
		find:             find,
		pool:             pool,
		runs:             eng.runs,
		runsForTx:        func(tx pgx.Tx) *scheduledrunrepo.Repository { return scheduledrunrepo.New(db.New(tx)) },
		jobs:             eng.client,
		wake:             make(chan struct{}, 1),
		orphaned:         eng.runOrphaned,
		closeAnalysisRun: eng.closeAnalysisRun,
	}

	scheduler, err := newScheduler(ctx, cfg, eng.runs, eng.dispatcher.Wake, time.Now().In(location))
	if err != nil {
		return err
	}
	if err = eng.runs.Heartbeat(ctx, ProcessName, instanceID); err != nil {
		return err
	}
	if err = eng.client.Start(ctx); err != nil {
		return fmt.Errorf("start River client: %w", err)
	}

	var background sync.WaitGroup
	background.Go(func() { eng.heartbeatLoop(ctx, instanceID) })
	background.Go(func() { eng.dispatcher.loop(ctx) })

	logger.Info(ctx, "Job engine started",
		slog.Int("registered_jobs", len(cronjobs.All(cfg))),
		slog.Int("scheduled_jobs", len(scheduler.Entries())))
	scheduler.Start()

	<-ctx.Done()
	stopScheduler(ctx, scheduler, gracefulShutdownTimeout(cfg))
	// Cancelling the start context began a soft stop; River cancels the
	// remaining job contexts itself once SoftStopTimeout elapses.
	<-eng.client.Stopped()
	background.Wait()
	return nil
}

func stopScheduler(ctx context.Context, scheduler *robfigcron.Cron, timeout time.Duration) {
	stopped := scheduler.Stop()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-stopped.Done():
	case <-timer.C:
		logger.Warn(ctx, "Cron scheduler shutdown timeout reached")
	}
}

func (e *engine) heartbeatLoop(ctx context.Context, instanceID string) {
	ticker := time.NewTicker(processHeartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := e.runs.Heartbeat(ctx, ProcessName, instanceID); err != nil {
				logger.Error(ctx, "Job engine heartbeat failed", logger.WithError(err))
			}
		}
	}
}

// runSettled reacts to a run reaching a terminal status: it reports a final
// failure, closes the analysis run when its last step finished, and wakes the
// dispatcher so steps waiting on this one start without delay.
func (e *engine) runSettled(ctx context.Context, run scheduledrunrepo.Run, status string, runErr error) {
	if status == scheduledrunrepo.StatusFailed {
		e.alert(ctx, "job_failed:"+run.JobName, describeFailure(run.JobName, runErr))
	}
	if run.AnalysisRunID != 0 {
		e.closeAnalysisRun(ctx, run.AnalysisRunID)
	}
	e.dispatcher.Wake()
}

func (e *engine) runOrphaned(ctx context.Context, orphan scheduledrunrepo.Orphan) {
	e.alert(ctx, "job_failed:"+orphan.JobName, describeFailure(orphan.JobName,
		errors.New("worker stopped while the run was in progress")))
	if orphan.AnalysisRunID != 0 {
		e.closeAnalysisRun(ctx, orphan.AnalysisRunID)
	}
}

func (e *engine) closeAnalysisRun(ctx context.Context, analysisRunID int64) {
	finished, done, err := e.runs.FinishAnalysisRunIfDone(ctx, analysisRunID)
	if err != nil {
		logger.Error(ctx, "Analysis run completion check failed",
			slog.Int64("analysis_run_id", analysisRunID), logger.WithError(err))
		return
	}
	if !done {
		return
	}
	duration := finished.FinishedAt.Sub(finished.CreatedAt).Round(time.Minute)
	logger.Info(ctx, "Nightly analysis finished",
		slog.Int64("analysis_run_id", finished.ID),
		slog.String("status", finished.Status),
		slog.Duration("duration", duration))
	if finished.Status != scheduledrunrepo.StatusPartial {
		return
	}
	steps, err := e.runs.AnalysisRunSteps(ctx, finished.ID)
	if err != nil {
		logger.Error(ctx, "Analysis run steps unavailable", logger.WithError(err))
	}
	var failed []string
	for _, step := range steps {
		if step.Status == scheduledrunrepo.StatusFailed {
			failed = append(failed, step.JobName)
		}
	}
	e.alert(ctx, fmt.Sprintf("analysis_partial:%d", finished.ID), fmt.Sprintf(
		"Nightly analysis finished after %s with failed steps: %s. Results of the failed steps are from an earlier night.",
		duration, strings.Join(failed, ", ")))
}

// drained chains drains: processed contract pages enqueue tender participant jobs.
func (e *engine) drained(ctx context.Context, queue string) {
	if queue != DrainContractChunks && queue != DrainArchivalTasks {
		return
	}
	// A collapsed wake-up is fine here: the sweep catches what it misses.
	if _, err := e.client.Insert(ctx, sweepArgs(DrainTenderParticipants), nil); err != nil {
		logger.Warn(ctx, "Tender participant drain wake-up failed", logger.WithError(err))
	}
}

func (e *engine) alert(ctx context.Context, key, text string) {
	if err := cronjobs.RaiseAlert(ctx, e.notifier, postgreskv.NewClient(e.queries), key, text); err != nil {
		logger.Error(ctx, "Operational alert failed", slog.String("alert", key), logger.WithError(err))
	}
}

// handlerDependencies returns handler dependencies bound to the pool of the
// lane the job runs in.
func handlerDependencies(
	pool, ingestPool *pgxpool.Pool,
	instanceID string,
	notifier cronjobs.Notifier,
) func(queue string) cronjobs.Dependencies {
	build := func(source *pgxpool.Pool) cronjobs.Dependencies {
		return cronjobs.Dependencies{
			TxSource:     source,
			Queries:      db.New(source),
			QueriesForTx: func(tx pgx.Tx) cronjobs.Queries { return db.New(tx) },
			WorkerID:     instanceID,
			Pool:         source,
			Notifier:     notifier,
		}
	}
	local, ingest := build(pool), build(ingestPool)
	return func(queue string) cronjobs.Dependencies {
		if queue == cronjobs.QueueIngest {
			return ingest
		}
		return local
	}
}

func buildDrains(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
	instanceID string,
) (map[string]drainFunc, error) {
	queries := db.New(pool)
	configService := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(queries))
	contractRepository := contractrepo.NewRepository(
		queries,
		pool,
		func(tx pgx.Tx) contractrepo.Queries { return db.New(tx) },
	)
	procurementClient := goszakupadapter.NewProcurementClient(
		cfg.Api.BaseUrl,
		cfg.Api.Token,
		&http.Client{Timeout: goszakupRequestTimeout},
	)
	argusClient, err := argusbootstrap.Connect(cfg)
	if err != nil {
		return nil, err
	}
	ingestion := contractservice.NewIngestionService(contractRepository, configService, procurementClient)
	if argusClient != nil {
		// Every fact saved to PostgreSQL is also sent to Argus.
		ingestion = contractservice.NewMirroringIngestionService(
			contractRepository, configService, procurementClient, argusClient,
		)
	}
	syncPipeline := syncpipelineservice.NewService(
		configService,
		ingestion,
		syncpipelinerepo.NewRepository(
			pool,
			queries,
			func(tx pgx.Tx) syncpipelinerepo.Queries { return db.New(tx) },
		),
		ingestion,
	)
	unloads, err := unloadexcelbootstrap.BuildWorker(ctx, cfg, unloadexcelbootstrap.Dependencies{
		TxSource:     pool,
		Queries:      queries,
		QueriesForTx: func(tx pgx.Tx) unloadexcelbootstrap.Queries { return db.New(tx) },
		WorkerID:     instanceID,
	})
	if err != nil {
		return nil, fmt.Errorf("create unload excel service: %w", err)
	}
	return map[string]drainFunc{
		DrainContractChunks: func(ctx context.Context) (int, error) {
			return syncPipeline.ProcessContractChunksOnce(ctx, instanceID)
		},
		DrainArchivalTasks: func(ctx context.Context) (int, error) {
			return syncPipeline.ProcessArchivalContractSyncTasksOnce(ctx, instanceID)
		},
		DrainTenderParticipants: func(ctx context.Context) (int, error) {
			return syncPipeline.ProcessTenderParticipantsOnce(ctx, instanceID)
		},
		DrainUnloads: unloads.ProcessUnloadRequestsOnce,
	}, nil
}

type telegramNotifier struct {
	adapter *tgadapter.Adapter
	topicID *int
}

func (n telegramNotifier) Notify(ctx context.Context, text string) error {
	return n.adapter.SendMessage(ctx, text, n.topicID)
}

func newNotifier(cfg *config.Config) (cronjobs.Notifier, error) {
	values, err := telegramconfig.Parse(cfg.Telegram)
	if err != nil {
		return nil, fmt.Errorf("telegram configuration: %w", err)
	}
	notifier := telegramNotifier{adapter: tgadapter.New(cfg.Telegram.Token, values.ChatID)}
	if values.TopicIDs.Errors != 0 {
		notifier.topicID = &values.TopicIDs.Errors
	}
	return notifier, nil
}

func processInstanceID() string {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	return fmt.Sprintf("%s-%d", hostname, os.Getpid())
}

func gracefulShutdownTimeout(cfg *config.Config) time.Duration {
	timeout, err := time.ParseDuration(cfg.Cron.Scheduler.GracefulShutdownTimeout)
	if err != nil || timeout <= 0 {
		return 30 * time.Second
	}
	return timeout
}
