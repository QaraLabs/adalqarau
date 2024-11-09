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

	if !cfg.Cron.ProcessContractsDiffEnabled {
		log.Println("Cron job disabled: processing contracts diff")
		return
	}

	log.Println("Cron job started: processing contracts diff")

	log.Println("Processing contracts diff...")
	if err := contractService.CalculateAndStoreContractDiffs(ctx); err != nil {
		log.Printf("Error processing contracts diff: %v", err)
	}

	log.Println("Cron job completed")
}
