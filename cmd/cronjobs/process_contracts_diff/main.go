package main

import (
	"context"
	"time"

	"github.com/RomanVassilchenko/DACA/cmd/cronjobs"
	contract_repo "github.com/RomanVassilchenko/DACA/internal/repository/contract"
	"github.com/RomanVassilchenko/DACA/internal/service/contract"
	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	cfg, dbConn, err := cronjobs.Init(ctx)
	if err != nil {
		log.WithError(err).Fatal("Failed to initialize")
	}

	contractRepo := contract_repo.NewContractRepository(dbConn)
	contractService := contract.NewContractService(contractRepo)

	if !cfg.Cron.ProcessContractsDiffEnabled {
		log.Println("Cron job disabled: processing contracts diff")
		return
	}

	log.Println("Cron job started: processing contracts diff")

	log.Println("Processing contracts diff...")
	if err := contractService.CalculateAndStoreContractDiffs(ctx, *cfg); err != nil {
		log.Printf("Error processing contracts diff: %v", err)
	}

	log.Println("Cron job completed")
}
