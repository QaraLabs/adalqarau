package main

import (
	"github.com/DACA-Project/daca-api/cmd/api/internal"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cfg := internal.InitializeApp()
	pool := internal.SetupDatabase(*cfg)
	defer pool.Close()

	deps := internal.SetupDependencies(*cfg, pool)
	grpcServer := internal.SetupGRPCServer(deps)
	httpServer := internal.SetupHTTPServer(deps)

	internal.ShutdownServers(grpcServer, httpServer)
}
