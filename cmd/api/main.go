package main

import (
	"context"

	"github.com/DACA-Project/daca-api/cmd/api/internal"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	ctx := context.Background()
	cfg := internal.InitializeApp()
	pool := internal.SetupDatabase(ctx, *cfg)
	defer pool.Close()

	deps := internal.SetupDependencies(ctx, *cfg, pool)
	grpcServer := internal.SetupGRPCServer(deps)
	httpServer := internal.SetupHTTPServer(deps)

	internal.ShutdownServers(ctx, grpcServer, httpServer)
}
