package main

import (
	"context"
	"log"

	"github.com/RomanVassilchenko/DACA/cmd/cronjobs"
	"github.com/RomanVassilchenko/DACA/internal/api/handlers"
	"github.com/RomanVassilchenko/DACA/internal/cron"
	"github.com/RomanVassilchenko/DACA/pkg/db"
	_ "github.com/lib/pq"
)

func main() {
	ctx := context.Background()
	cfg, dbConn, err := cronjobs.Init(ctx)
	if err != nil {
		log.Fatalf("Failed to initialize: %v", err)
	}

	contractRepo := db.NewContractRepository(dbConn)
	contractService := handlers.NewContractService(contractRepo)

	cron.ProcessContractsDiffCron(ctx, contractService, dbConn, *cfg)
}
