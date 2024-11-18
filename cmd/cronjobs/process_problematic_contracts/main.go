package main

import (
	"context"
	"time"

	"github.com/RomanVassilchenko/DACA/cmd/cronjobs"
	problematic_repo "github.com/RomanVassilchenko/DACA/internal/repository/problematic_contracts"
	problematic "github.com/RomanVassilchenko/DACA/internal/service/problematic_contracts"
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

	contractRepo := problematic_repo.NewProblematicContractRepository(dbConn)
	contractService := problematic.NewProblematicContractService(contractRepo)

	if !cfg.Cron.ProcessProblematicContractsEnabled {
		log.Println("Cron job disabled: processing problematic contracts")
		return
	}

	log.Println("Cron job started: processing problematic contracts")

	if err := contractService.IdentifyAndStoreProblematicContracts(ctx); err != nil {
		log.Printf("Error processing problematic contracts: %v", err)
	}

	log.Println("Cron job completed")
}
