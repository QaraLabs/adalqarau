package sync_contracts

import (
	"context"
	"database/sql"
	"time"

	"github.com/RomanVassilchenko/DACA/config"
	contract_repo "github.com/RomanVassilchenko/DACA/internal/repository/contract"
	contract_service "github.com/RomanVassilchenko/DACA/internal/service/contract"
	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
)

func RunSyncContractsCron(cfg *config.Config, dbConn *sql.DB) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	contractRepo := contract_repo.NewContractRepository(dbConn)
	contractService := contract_service.NewContractService(contractRepo)

	if !cfg.Cron.FetchContractsEnabled {
		log.Println("Cron job disabled: fetching contracts")
		return
	}

	log.Println("Cron job started: fetching contracts")

	if err := contractService.FetchContracts(ctx, *cfg); err != nil {
		log.Printf("Error fetching contracts: %v", err)
	}
}
