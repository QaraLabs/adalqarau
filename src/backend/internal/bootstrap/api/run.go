package api

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
)

// Run composes and serves the API until the context is canceled.
func Run(ctx context.Context) error {
	cfg, err := InitializeApp()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	ctx = logger.InitLogger(ctx, cfg.IsLocal())
	pool, err := SetupDatabase(ctx, *cfg)
	if err != nil {
		return fmt.Errorf("setup database: %w", err)
	}
	defer pool.Close()

	queries := db.New(pool)
	queriesForTx := func(tx pgx.Tx) Queries { return db.New(tx) }
	deps, err := SetupDependencies(ctx, *cfg, pool, queries, queriesForTx)
	if err != nil {
		return fmt.Errorf("setup dependencies: %w", err)
	}

	connectServer, serveErrors, err := SetupConnectServer(ctx, deps)
	if err != nil {
		return fmt.Errorf("setup Connect server: %w", err)
	}
	if err = ShutdownConnectServer(ctx, connectServer, serveErrors, deps); err != nil {
		return fmt.Errorf("serve Connect API: %w", err)
	}
	return nil
}
