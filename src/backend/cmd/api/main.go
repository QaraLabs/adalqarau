package main

import (
	"context"

	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"

	"github.com/DACA-Project/daca/src/backend/cmd/api/internal"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	ctx := context.Background()
	cfg := internal.InitializeApp()

	// Initialize logger and add to context
	ctx = logger.InitLogger(ctx, cfg.IsLocal())

	go internal.ServeSwaggerUI(ctx)

	pool := internal.SetupDatabase(ctx, *cfg)
	// Note: pool.Close() is now handled by graceful shutdown manager

	deps := internal.SetupDependencies(ctx, *cfg, pool)

	// Single Connect server replaces both gRPC and HTTP servers
	connectServer := internal.SetupConnectServer(ctx, deps)

	// Use enhanced shutdown with dependency cleanup
	internal.ShutdownConnectServer(ctx, connectServer, deps)
}
