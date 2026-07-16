package api

import (
	"context"
	"fmt"
	"os"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/e2elifecycle"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Main() {
	ctx := context.Background()
	cfg, err := InitializeApp()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error: load configuration: %v\n", err)
		os.Exit(1)
	}

	ctx = logger.InitLogger(ctx, cfg.IsLocal())
	pool, err := SetupDatabase(ctx, *cfg)
	if err != nil {
		logger.Fatal(ctx, "Database setup error", logger.WithError(err))
	}
	e2eLifecyclePool, err := e2elifecycle.OpenConfiguredPool(ctx, cfg)
	if err != nil {
		logger.Fatal(ctx, "E2E lifecycle database setup error", logger.WithError(err))
	}

	queries := db.New(pool)
	queriesForTx := func(tx pgx.Tx) Queries { return db.New(tx) }
	deps, err := SetupDependencies(
		ctx,
		*cfg,
		pool,
		queries,
		queriesForTx,
		e2eLifecyclePool,
		func(conn *pgxpool.Conn) e2elifecycle.Queries { return db.New(conn) },
	)
	if err != nil {
		logger.Fatal(ctx, "Dependency setup error", logger.WithError(err))
	}

	connectServer, serveErrors, err := SetupConnectServer(ctx, deps)
	if err != nil {
		logger.Fatal(ctx, "Connect server setup error", logger.WithError(err))
	}
	err = ShutdownConnectServer(ctx, connectServer, serveErrors, deps)
	if e2eLifecyclePool != nil {
		e2eLifecyclePool.Close()
	}
	if err != nil {
		logger.Error(ctx, "Connect server exited unexpectedly", logger.WithError(err))
		os.Exit(1)
	}
}
