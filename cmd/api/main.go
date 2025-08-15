package main

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/cmd/api/internal"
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
	grpcServer := internal.SetupGRPCServer(ctx, deps)
	httpServer := internal.SetupHTTPServer(ctx, deps)

	// Use enhanced shutdown with dependency cleanup
	internal.ShutdownServersWithDependencies(ctx, grpcServer, httpServer, deps)
}
