package api

import (
	"context"
	"fmt"
	"os"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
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

	queries := db.New(pool)
	queriesForTx := func(tx pgx.Tx) Queries { return db.New(tx) }
	deps, err := SetupDependencies(
		ctx,
		*cfg,
		pool,
		queries,
		queriesForTx,
	)
	if err != nil {
		logger.Fatal(ctx, "Dependency setup error", logger.WithError(err))
	}

	connectServer, serveErrors, err := SetupConnectServer(ctx, deps)
	if err != nil {
		logger.Fatal(ctx, "Connect server setup error", logger.WithError(err))
	}
	err = ShutdownConnectServer(ctx, connectServer, serveErrors, deps)

	if err != nil {
		logger.Error(ctx, "Connect server exited unexpectedly", logger.WithError(err))
		os.Exit(1)
	}
}
