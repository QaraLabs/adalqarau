package main

import (
	"context"
	"log"
	"time"

	"github.com/RomanVassilchenko/DACA/cmd/cronjobs"
	"github.com/RomanVassilchenko/DACA/internal/repository"
	"github.com/RomanVassilchenko/DACA/internal/service"
	_ "github.com/lib/pq"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cfg, dbConn, err := cronjobs.Init(ctx)
	if err != nil {
		log.Fatalf("Failed to initialize: %v", err)
	}

	contractRepo := repository.NewContractRepository(dbConn)
	contractService := service.NewContractService(contractRepo)

	if !cfg.Cron.FetchContractsEnabled {
		log.Println("Cron job disabled: fetching contracts")
		return
	}

	log.Println("Cron job started: fetching contracts")

	if err := contractService.FetchContracts(ctx, cfg.API); err != nil {
		log.Printf("Error fetching contracts: %v", err)
	}
}
