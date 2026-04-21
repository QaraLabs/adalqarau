package main

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"

	"github.com/QaraLabs/adalqarau/src/backend/cmd/api/internal"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	ctx := context.Background()
	cfg := internal.InitializeApp()

	// Initialize logger and add to context
	ctx = logger.InitLogger(ctx, cfg.IsLocal())

	pool := internal.SetupDatabase(ctx, *cfg)

	deps := internal.SetupDependencies(ctx, *cfg, pool)

	connectServer := internal.SetupConnectServer(ctx, deps)

	internal.ShutdownConnectServer(ctx, connectServer, deps)
}
