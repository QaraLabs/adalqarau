package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	analyticsadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/analytics"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/goszakup"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/analytics"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/postgres"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/telegramconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/syncing"
	"github.com/QaraLabs/adalqarau/src/backend/internal/telegram"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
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
	// The analytics build waits on the analytics service; ingestion pages
	// wait on the procurement source.
	analysisStatementTimeout = "190min"
	ingestStatementTimeout   = "170min"
	lockTimeout              = "10min"
	goszakupRequestTimeout   = 30 * time.Second

	// Connections kept for River's listener, producers, and the heartbeat.
	reservedJobConns = 3
	// Headroom in the default pool size above what the lanes strictly need.
	spareConns = 3

	maintenanceWorkers = 2
	syncWorkers        = 2
	syncTenderWorkers  = 3
	exportLaneWorkers  = 1

	// defaultJobTimeout applies to a worker that sets no timeout of its own.
	defaultJobTimeout = 10 * time.Minute
	// rescueStuckJobsAfter is how long a running job may go without finishing
	// before River assumes its worker died and runs it again. River waits at
	// least the job's own timeout, so a long build is never run twice.
	rescueStuckJobsAfter = 15 * time.Minute
	// Finished jobs stay a week: the admin view shows them, the build reads
	// its last fingerprint from them, and a tender observed again within the
	// incremental window's overlap is recognised by its completed job.
	completedJobRetention = 7 * 24 * time.Hour
	failedJobRetention    = 30 * 24 * time.Hour
)

// Run composes and serves the job engine until the context is canceled.
func Run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	location, err := time.LoadLocation(cfg.Cron.Scheduler.Timezone)
	if err != nil {
		return fmt.Errorf("load scheduler timezone: %w", err)
	}

	analysisWorkers := max(cfg.Cron.Scheduler.AnalysisWorkers, 1)
	ingestWorkers := max(cfg.Cron.Scheduler.IngestWorkers, 1)

	// River and the analysis and maintenance lanes share this pool. River's
	// listener and producers need their own connections besides the lanes'.
	jobConns := analysisWorkers + maintenanceWorkers + reservedJobConns
	pool, err := openPool(ctx, cfg, "CRON", int32(jobConns+spareConns), analysisStatementTimeout)
	if err != nil {
		return fmt.Errorf("setup job database: %w", err)
	}
	defer pool.Close()
	if err = requirePoolSize(pool, "CRON_DB_MAX_CONNS", jobConns); err != nil {
		return err
	}
	// Lanes that wait on the procurement source or on exports have their
	// own pool, so a slow source cannot starve River.
	ingestConns := ingestWorkers + syncWorkers + syncTenderWorkers + exportLaneWorkers
	ingestPool, err := openPool(ctx, cfg, "SYNC", int32(ingestConns+spareConns), ingestStatementTimeout)
	if err != nil {
		return fmt.Errorf("setup ingest database: %w", err)
	}
	defer ingestPool.Close()
	if err = requirePoolSize(ingestPool, "SYNC_DB_MAX_CONNS", ingestConns); err != nil {
		return err
	}

	notifier, err := newNotifier(logger, cfg)
	if err != nil {
		return err
	}
	analyticsClient, err := analytics.Connect(cfg)
	if err != nil {
		return err
	}
	queries := db.New(pool)
	ingestQueries := db.New(ingestPool)
	deps := &dependencies{
		logger:            logger,
		cfg:               cfg,
		startedAt:         time.Now(),
		location:          location,
		pool:              pool,
		queries:           queries,
		ingestPool:        ingestPool,
		ingestQueries:     ingestQueries,
		analytics:         analyticsClient,
		goszakupTransport: newGoszakupTransport(),
		alerts:            &alerter{logger: logger, notifier: notifier, sent: postgreskv.NewClient(queries)},
	}
	deps.contractSync = newContractSync(logger, cfg, ingestQueries, analyticsClient, deps.goszakupTransport)
	if deps.exports, err = newExportWorkers(ctx, logger, cfg, ingestPool, ingestQueries); err != nil {
		return err
	}

	client, err := newClient(pool, deps)
	if err != nil {
		return err
	}
	return serve(ctx, logger, client, queries)
}

// newClient configures River with every queue, worker, and schedule.
func newClient(pool *pgxpool.Pool, deps *dependencies) (*river.Client[pgx.Tx], error) {
	cfg := deps.cfg
	periodic, err := periodicJobs(cfg, deps.location)
	if err != nil {
		return nil, err
	}
	workers := river.NewWorkers()
	registerWorkers(workers, deps)
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Schema: RiverSchema,
		Logger: deps.logger,
		Queues: map[string]river.QueueConfig{
			QueueAnalysis:    {MaxWorkers: max(cfg.Cron.Scheduler.AnalysisWorkers, 1)},
			QueueIngest:      {MaxWorkers: max(cfg.Cron.Scheduler.IngestWorkers, 1)},
			QueueMaintenance: {MaxWorkers: maintenanceWorkers},
			QueueSync:        {MaxWorkers: syncWorkers},
			QueueSyncTenders: {MaxWorkers: syncTenderWorkers},
			QueueExport:      {MaxWorkers: exportLaneWorkers},
		},
		Workers:                     workers,
		PeriodicJobs:                periodic,
		ErrorHandler:                deps.alerts,
		JobTimeout:                  defaultJobTimeout,
		RescueStuckJobsAfter:        rescueStuckJobsAfter,
		CompletedJobRetentionPeriod: completedJobRetention,
		CancelledJobRetentionPeriod: failedJobRetention,
		DiscardedJobRetentionPeriod: failedJobRetention,
		// Jobs still running when the deadline passes are interrupted and
		// resume after the restart without spending an attempt.
		SoftStopTimeout: gracefulShutdownTimeout(cfg),
	})
	if err != nil {
		return nil, fmt.Errorf("create River client: %w", err)
	}
	return client, nil
}

// serve runs River until the context is canceled, then waits for running jobs
// to stop.
func serve(ctx context.Context, logger *slog.Logger, client *river.Client[pgx.Tx], queries *db.Queries) error {
	instanceID := processInstanceID()
	if err := heartbeat(ctx, queries, instanceID); err != nil {
		return err
	}
	if err := client.Start(ctx); err != nil {
		return fmt.Errorf("start River client: %w", err)
	}
	logger.InfoContext(ctx, "Job engine started")

	ticker := time.NewTicker(processHeartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			// Cancelling the start context began a soft stop; River cancels
			// the remaining job contexts itself once SoftStopTimeout elapses.
			<-client.Stopped()
			return nil
		case <-ticker.C:
			if err := heartbeat(ctx, queries, instanceID); err != nil && ctx.Err() == nil {
				logger.ErrorContext(ctx, "Job engine heartbeat failed", logging.WithError(err))
			}
		}
	}
}

func heartbeat(ctx context.Context, queries *db.Queries, instanceID string) error {
	if err := queries.UpsertOperationalProcessHeartbeat(ctx, db.UpsertOperationalProcessHeartbeatParams{
		ProcessName: ProcessName,
		InstanceID:  instanceID,
	}); err != nil {
		return fmt.Errorf("record process heartbeat: %w", err)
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
	return postgres.Open(ctx, cfg, postgres.Profile{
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

// dependencies are what the workers share. Workers on the lanes that wait on
// the procurement source or on exports use the ingest pool.
type dependencies struct {
	logger            *slog.Logger
	cfg               *config.Config
	startedAt         time.Time
	location          *time.Location
	pool              *pgxpool.Pool
	queries           *db.Queries
	ingestPool        *pgxpool.Pool
	ingestQueries     *db.Queries
	analytics         *analyticsadapter.Client
	goszakupTransport *http.Transport
	alerts            *alerter
	contractSync      *syncing.Service
	exports           *exportWorkers
}

func newGoszakupTransport() *http.Transport {
	var transport *http.Transport
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = base.Clone()
	} else {
		transport = &http.Transport{}
	}
	transport.MaxIdleConns = 32
	transport.MaxIdleConnsPerHost = 16
	transport.IdleConnTimeout = 90 * time.Second
	return transport
}

func (d *dependencies) businessConfig() *serviceconfigsvc.Service {
	return serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(d.queries))
}

func (d *dependencies) procurementSource(timeout time.Duration) *goszakup.ProcurementClient {
	return goszakup.NewProcurementClient(d.logger, d.cfg.Api.BaseUrl, d.cfg.Api.Token, &http.Client{
		Timeout:   timeout,
		Transport: d.goszakupTransport,
	})
}

func newContractSync(
	logger *slog.Logger,
	cfg *config.Config,
	queries *db.Queries,
	facts *analyticsadapter.Client,
	transport http.RoundTripper,
) *syncing.Service {
	configService := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(queries))
	ingestionStore := syncing.NewIngestionStore(queries)
	source := goszakup.NewProcurementClient(logger, cfg.Api.BaseUrl, cfg.Api.Token,
		&http.Client{Timeout: goszakupRequestTimeout, Transport: transport})
	ingestion := syncing.NewIngestionService(logger, ingestionStore, configService, source, facts)
	return syncing.NewService(logger, configService, ingestionStore, syncing.NewStore(queries), ingestion)
}

// disabledNotifier drops operational alerts. The alerter has already logged
// the alert by the time it asks the notifier to deliver it.
type disabledNotifier struct{}

func (disabledNotifier) Notify(context.Context, string) error { return nil }

// newNotifier honors the same telegram.error_notifications.enabled switch as
// the API, so turning Telegram error reports off silences the worker too.
func newNotifier(logger *slog.Logger, cfg *config.Config) (Notifier, error) {
	if !cfg.Telegram.ErrorNotifications.Enabled {
		return disabledNotifier{}, nil
	}
	values, err := telegramconfig.Parse(cfg.Telegram)
	if err != nil {
		return nil, fmt.Errorf("telegram configuration: %w", err)
	}
	notifier := telegramNotifier{adapter: telegram.NewHTTPAdapter(logger, cfg.Telegram.Token, values.ChatID)}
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
