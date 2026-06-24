package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	syncpipelinerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/syncpipeline"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	syncpipelineservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/syncpipeline"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/dbpool"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxConnectionLifetime  = 30 * time.Minute
	maxConnectionIdleTime  = 5 * time.Minute
	databaseConnectTimeout = 10 * time.Second
	statementTimeout       = "170min"
	lockTimeout            = "10min"
	workerLoopInterval     = 5 * time.Second
)

func main() {
	ctx := context.Background()

	cfg, err := config.LoadConfig()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error: load config: %v\n", err)
		os.Exit(1)
	}

	ctx = logger.InitLogger(ctx, cfg.IsLocal())
	pool, err := setupDatabase(ctx, cfg)
	if err != nil {
		logger.Fatal(ctx, "Database setup error", logger.WithError(err))
	}
	defer pool.Close()

	runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err = run(runCtx, cfg, pool); err != nil {
		logger.Fatal(ctx, "Sync worker stopped with error", logger.WithError(err))
	}
}

func run(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) error {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	workerID := fmt.Sprintf("%s-%d", hostname, os.Getpid())

	svc := newSyncPipelineService(pool)
	ticker := time.NewTicker(workerLoopInterval)
	defer ticker.Stop()

	logger.Info(ctx, "Starting contract sync worker", slog.String("worker_id", workerID))

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			contractCount, contractErr := svc.ProcessContractChunksOnce(ctx, *cfg, workerID)
			if contractErr != nil {
				logger.Error(ctx, "Contract sync worker loop failed", logger.WithError(contractErr))
			}

			tenderCount, tenderErr := svc.ProcessTenderParticipantsOnce(ctx, *cfg, workerID)
			if tenderErr != nil {
				logger.Error(
					ctx,
					"Tender participant sync worker loop failed",
					logger.WithError(tenderErr),
				)
			}

			if contractCount > 0 || tenderCount > 0 {
				logger.Info(ctx, "Contract sync worker loop completed",
					slog.Int("contract_chunks", contractCount),
					slog.Int("tender_jobs", tenderCount))
			}
		}
	}
}

func newSyncPipelineService(pool *pgxpool.Pool) *syncpipelineservice.Service {
	contractRepository := contractrepo.NewContractRepository(pool)
	configRepository := serviceconfigsvc.NewService(pool)
	syncRepository := syncpipelinerepo.NewRepository(pool)
	contractService := contractservice.NewContractService(contractRepository, configRepository)

	return syncpipelineservice.NewService(
		configRepository,
		contractRepository,
		syncRepository,
		contractService,
	)
}

func setupDatabase(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	hostPort := net.JoinHostPort(cfg.Database.Host, cfg.Database.Port)
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DbName)

	parseConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}

	parseConfig.MaxConnLifetime = maxConnectionLifetime
	parseConfig.MaxConnIdleTime = maxConnectionIdleTime
	parseConfig.ConnConfig.ConnectTimeout = databaseConnectTimeout
	parseConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	parseConfig.ConnConfig.RuntimeParams["statement_timeout"] = statementTimeout
	parseConfig.ConnConfig.RuntimeParams["lock_timeout"] = lockTimeout
	if err = dbpool.ApplyEnv(parseConfig, dbpool.Options{
		MaxConns:          4,
		HealthCheckPeriod: time.Minute,
	}); err != nil {
		return nil, fmt.Errorf("configure database pool: %w", err)
	}

	pgxPool, err := pgxpool.NewWithConfig(ctx, parseConfig)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	if err = pgxPool.Ping(ctx); err != nil {
		pgxPool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pgxPool, nil
}
