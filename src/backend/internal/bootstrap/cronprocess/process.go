package cronprocess

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	bootstrappostgres "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/postgres"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/cron"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxConnectionLifetime  = 30 * time.Minute
	maxConnectionIdleTime  = 5 * time.Minute
	databaseConnectTimeout = 10 * time.Second
	statementTimeout       = "190min"
	lockTimeout            = "10min"
)

func OpenDatabase(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	workerCount := max(1, cfg.Cron.Scheduler.MaxConcurrentJobs)
	return bootstrappostgres.Open(ctx, cfg, bootstrappostgres.Profile{
		EnvironmentPrefix: "CRON",
		MaxConns:          int32(workerCount + 2),
		MaxConnLifetime:   maxConnectionLifetime,
		MaxConnIdleTime:   maxConnectionIdleTime,
		ConnectTimeout:    databaseConnectTimeout,
		HealthCheckPeriod: time.Minute,
		StatementTimeout:  statementTimeout,
		LockTimeout:       lockTimeout,
		Ping:              true,
	})
}

func NewQueries(pool *pgxpool.Pool) *db.Queries {
	return db.New(pool)
}

func Dependencies(pool *pgxpool.Pool) (cronjobs.Dependencies, *cron.AdvisoryLockManager) {
	queries := db.New(pool)
	queriesForTx := func(tx pgx.Tx) cronjobs.Queries { return db.New(tx) }
	advisoryQueries := func(conn *pgxpool.Conn) cron.AdvisoryQueries { return db.New(conn) }
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	return cronjobs.Dependencies{
		TxSource:     pool,
		Queries:      queries,
		QueriesForTx: queriesForTx,
		WorkerID:     fmt.Sprintf("%s-%d", hostname, os.Getpid()),
		Pool:         pool,
	}, cron.NewAdvisoryLockManager(pool, advisoryQueries)
}

func JobTimeout(jobConfig config.JobConfig) time.Duration {
	timeout, err := time.ParseDuration(cron.JobTimeout(jobConfig))
	if err != nil || timeout <= 0 {
		return 24 * time.Hour
	}
	return timeout
}
