package api

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	bootstrappostgres "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/postgres"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/telegramconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/health"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// MaxConnectionLifetime defines the maximum lifetime for database connections.
	MaxConnectionLifetime = 30 * time.Minute
	// MaxConnectionIdleTime defines the maximum idle time for database connections.
	MaxConnectionIdleTime = 5 * time.Minute
	// DatabaseConnectTimeout defines the timeout for database connection attempts.
	DatabaseConnectTimeout = 10 * time.Second
	// DatabasePingTimeout defines the timeout for verifying database connectivity.
	DatabasePingTimeout = 10 * time.Second
	// DatabaseReadinessTimeout bounds startup schema-readiness checks.
	DatabaseReadinessTimeout = 10 * time.Second
)

// notificationQueueReadiness is the query the startup check runs. It stays an
// interface so tests can answer it without a database.
type notificationQueueReadiness interface {
	IsUnloadCreationNotificationQueueIndexReady(context.Context) (bool, error)
}

type Dependencies struct {
	RPCMounts       []mountRPC
	AuthSvc         *auth.Service
	TelegramSvc     *telegram.Service
	Config          *config.Config
	CTX             context.Context
	Cancel          context.CancelFunc
	ShutdownManager *GracefulShutdownManager
	Pool            *pgxpool.Pool
	HealthHandler   *health.Handler
}

func InitializeApp() (*config.Config, error) {
	const op = "internal.InitializeApp"

	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("%s: load configuration: %w", op, err)
	}

	return cfg, nil
}

func SetupDatabase(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	pool, err := bootstrappostgres.Open(ctx, &cfg, bootstrappostgres.Profile{
		EnvironmentPrefix: "API",
		MaxConns:          8,
		MaxConnLifetime:   MaxConnectionLifetime,
		MaxConnIdleTime:   MaxConnectionIdleTime,
		ConnectTimeout:    DatabaseConnectTimeout,
		HealthCheckPeriod: time.Minute,
		Ping:              true,
		PingTimeout:       DatabasePingTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("internal.SetupDatabase: %w", err)
	}
	return pool, nil
}

func SetupDependencies(
	ctx context.Context,
	cfg config.Config,
	pool *pgxpool.Pool,
	queries *db.Queries,
) (*Dependencies, error) {
	const op = "internal.SetupDependencies"
	telegramValues, err := telegramconfig.Parse(cfg.Telegram)
	if err != nil {
		return nil, fmt.Errorf("%s: telegram configuration: %w", op, err)
	}

	err = ensureDatabaseReadiness(ctx, queries, DatabaseReadinessTimeout)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// Create shutdown manager early
	shutdownManager := NewGracefulShutdownManager()

	// Register database cleanup
	SetupDatabaseShutdown(shutdownManager, pool)

	storageClient, err := adapter.NewClient(ctx, &cfg.ObjectStorage)
	if err != nil {
		return nil, fmt.Errorf("%s: create object storage client: %w", op, err)
	}
	s3 := adapter.NewAdapter(storageClient, cfg.ObjectStorage.PublicUrl, cfg.ObjectStorage.Bucket)
	kvStore := postgreskv.NewClient(queries)

	wired, err := newWiring(&cfg, pool, queries, s3, kvStore, telegramValues)
	if err != nil {
		return nil, fmt.Errorf("%s: setup services: %w", op, err)
	}
	rpcMounts, err := wireRPCServices(wired)
	if err != nil {
		return nil, fmt.Errorf("%s: setup services: %w", op, err)
	}

	// Setup health checker and handler
	healthChecker := health.NewCheckerWithQueries(pool, queries, s3)
	healthHandler := health.NewHandler(healthChecker)

	ctx, cancel := context.WithCancel(ctx)

	return &Dependencies{
		RPCMounts:       rpcMounts,
		AuthSvc:         wired.auth,
		TelegramSvc:     wired.telegram,
		Config:          &cfg,
		CTX:             ctx,
		Cancel:          cancel,
		ShutdownManager: shutdownManager,
		Pool:            pool,
		HealthHandler:   healthHandler,
	}, nil
}

func ensureDatabaseReadiness(
	ctx context.Context,
	queries notificationQueueReadiness,
	timeout time.Duration,
) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	return ensureUnloadCreationNotificationQueueReady(ctx, queries)
}

func ensureUnloadCreationNotificationQueueReady(
	ctx context.Context,
	queries notificationQueueReadiness,
) error {
	ready, err := queries.IsUnloadCreationNotificationQueueIndexReady(ctx)
	if err != nil {
		return fmt.Errorf("check unload creation-notification queue index: %w", err)
	}
	if !ready {
		return fmt.Errorf(
			"unload creation-notification queue requires its exact ready, valid partial index; run the bounded migrator before starting the API",
		)
	}
	return nil
}
