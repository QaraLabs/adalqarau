package e2elifecycle

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

const (
	directConnectTimeout = 5 * time.Second
	directPingTimeout    = 5 * time.Second
)

func OpenDirectPool(
	ctx context.Context,
	settings config.E2ELifecycleDatabaseSettings,
) (*pgxpool.Pool, error) {
	if settings.DSN == "" {
		return nil, nil
	}
	poolConfig, err := pgxpool.ParseConfig(settings.DSN)
	if err != nil {
		return nil, fmt.Errorf("parse E2E lifecycle database: %w", err)
	}
	poolConfig.MaxConns = settings.MaxConns
	poolConfig.MaxConnLifetime = 30 * time.Minute
	poolConfig.MaxConnIdleTime = 5 * time.Minute
	poolConfig.HealthCheckPeriod = time.Minute
	poolConfig.ConnConfig.ConnectTimeout = directConnectTimeout
	poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	poolConfig.ConnConfig.RuntimeParams["application_name"] = "adalqarau-e2e-lifecycle"
	poolConfig.ConnConfig.RuntimeParams["lock_timeout"] = "5s"
	poolConfig.ConnConfig.RuntimeParams["statement_timeout"] = "10s"
	if err = rejectPgBouncerEndpoint(ctx, poolConfig.ConnConfig); err != nil {
		return nil, err
	}
	poolConfig.AfterConnect = func(connectCtx context.Context, conn *pgx.Conn) error {
		var poolMode string
		probeErr := conn.QueryRow(connectCtx, "SHOW pool_mode").Scan(&poolMode)
		if probeErr == nil {
			return fmt.Errorf("E2E lifecycle database must not use PgBouncer pool mode %q", poolMode)
		}
		var pgErr *pgconn.PgError
		if !errors.As(probeErr, &pgErr) || pgErr.Code != "42704" {
			return fmt.Errorf("verify direct E2E lifecycle database: %w", probeErr)
		}
		return nil
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("open E2E lifecycle database: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, directPingTimeout)
	defer cancel()
	if err = pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping direct E2E lifecycle database: %w", err)
	}
	return pool, nil
}

func rejectPgBouncerEndpoint(ctx context.Context, directConfig *pgx.ConnConfig) error {
	probeConfig := directConfig.Copy()
	probeConfig.Database = "pgbouncer"
	probeConfig.RuntimeParams = map[string]string{
		"application_name": "adalqarau-e2e-lifecycle-probe",
	}
	probeCtx, cancel := context.WithTimeout(ctx, directConnectTimeout)
	defer cancel()
	conn, err := pgx.ConnectConfig(probeCtx, probeConfig)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "3D000" {
			return nil
		}
		return fmt.Errorf("verify E2E lifecycle endpoint is direct PostgreSQL: %w", err)
	}
	defer func() {
		closeCtx, closeCancel := context.WithTimeout(context.Background(), directConnectTimeout)
		defer closeCancel()
		_ = conn.Close(closeCtx)
	}()

	var poolMode string
	err = conn.QueryRow(probeCtx, "SHOW pool_mode").Scan(&poolMode)
	if err == nil {
		return fmt.Errorf("E2E lifecycle database must not use PgBouncer pool mode %q", poolMode)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "42704" {
		return nil
	}
	return fmt.Errorf("verify E2E lifecycle endpoint is direct PostgreSQL: %w", err)
}

func OpenConfiguredPool(
	ctx context.Context,
	cfg *config.Config,
) (*pgxpool.Pool, error) {
	e2eSettings, err := cfg.E2ESettings()
	if err != nil {
		return nil, fmt.Errorf("load E2E settings: %w", err)
	}
	databaseSettings, err := config.E2ELifecycleDatabaseSettingsFromEnv(e2eSettings.Enabled)
	if err != nil {
		return nil, err
	}
	return OpenDirectPool(ctx, databaseSettings)
}
