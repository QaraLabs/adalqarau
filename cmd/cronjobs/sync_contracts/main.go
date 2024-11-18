package main

import (
	"context"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/RomanVassilchenko/DACA/cmd/cronjobs"
	contract_repo "github.com/RomanVassilchenko/DACA/internal/repository/contract"
	"github.com/RomanVassilchenko/DACA/internal/service/contract"
	_ "github.com/lib/pq"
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

	if !cfg.Cron.FetchContractsEnabled {
		log.Println("Cron job disabled: fetching contracts")
		return
	}

	log.Println("Cron job started: fetching contracts")

	if err := contractService.FetchContracts(ctx, *cfg); err != nil {
		log.Printf("Error fetching contracts: %v", err)
	}
}
