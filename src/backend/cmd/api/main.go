package main

import (
	"context"
	"fmt"
	"os"

	"github.com/QaraLabs/adalqarau/src/backend/cmd/api/internal"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	ctx := context.Background()
	cfg, err := internal.InitializeApp()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error: load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger and add to context
	ctx = logger.InitLogger(ctx, cfg.IsLocal())

	pool, err := internal.SetupDatabase(ctx, *cfg)
	if err != nil {
		logger.Fatal(ctx, "Database setup error", logger.WithError(err))
	}

	queries := db.New(pool)
	queriesForTx := func(tx pgx.Tx) internal.Queries {
		return db.New(tx)
	}
	deps, err := internal.SetupDependencies(ctx, *cfg, pool, queries, queriesForTx)
	if err != nil {
		logger.Fatal(ctx, "Dependency setup error", logger.WithError(err))
	}

	connectServer, serveErrors, err := internal.SetupConnectServer(ctx, deps)
	if err != nil {
		logger.Fatal(ctx, "Connect server setup error", logger.WithError(err))
	}

	shutdownErr := internal.ShutdownConnectServer(ctx, connectServer, serveErrors, deps)
	if shutdownErr != nil {
		logger.Error(ctx, "Connect server exited unexpectedly", logger.WithError(shutdownErr))
		os.Exit(1)
	}
}
