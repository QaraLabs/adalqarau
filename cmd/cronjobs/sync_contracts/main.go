package sync_contracts

import (
	"context"
	"database/sql"

	"github.com/DACA-Project/daca-api/config"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	contract_service "github.com/DACA-Project/daca-api/internal/service/contract"
	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
)

func RunSyncContractsCron(cfg *config.Config, dbConn *sql.DB) {
	ctx := context.Background()

	contractRepo := contract_repo.NewContractRepository(dbConn)
	contractService := contract_service.NewContractService(contractRepo, nil)

	if !cfg.Cron.FetchContractsEnabled {
		log.Println("Cron job disabled: fetching contracts")
		return
	}

	log.Println("Cron job started: fetching contracts")

	if err := contractService.FetchContracts(ctx, *cfg); err != nil {
		log.Printf("Error fetching contracts: %v", err)
	}
}
