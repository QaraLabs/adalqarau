package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Profile struct {
	EnvironmentPrefix string
	MaxConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	ConnectTimeout    time.Duration
	HealthCheckPeriod time.Duration
	StatementTimeout  string
	LockTimeout       string
	Ping              bool
	PingTimeout       time.Duration
}

func Open(ctx context.Context, cfg *config.Config, profile Profile) (*pgxpool.Pool, error) {
	databaseConfig := *cfg
	if host := componentEnv(profile.EnvironmentPrefix, "DB_HOST"); host != "" {
		databaseConfig.Database.Host = host
	}
	poolConfig, err := pgxpool.ParseConfig(config.DatabaseDSN(databaseConfig))
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}

	poolConfig.MaxConnLifetime = profile.MaxConnLifetime
	poolConfig.MaxConnIdleTime = profile.MaxConnIdleTime
	poolConfig.ConnConfig.ConnectTimeout = profile.ConnectTimeout
	poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	if profile.StatementTimeout != "" {
		poolConfig.ConnConfig.RuntimeParams["statement_timeout"] = profile.StatementTimeout
	}
	if profile.LockTimeout != "" {
		poolConfig.ConnConfig.RuntimeParams["lock_timeout"] = profile.LockTimeout
	}
	if err = applyPoolEnvironment(poolConfig, profile); err != nil {
		return nil, fmt.Errorf("configure database pool: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	if !profile.Ping {
		return pool, nil
	}

	pingCtx := ctx
	cancel := func() {}
	if profile.PingTimeout > 0 {
		pingCtx, cancel = context.WithTimeout(ctx, profile.PingTimeout)
	}
	defer cancel()
	if err = pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}
