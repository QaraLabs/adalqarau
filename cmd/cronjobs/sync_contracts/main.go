package sync_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/jackc/pgx/v5/pgxpool"
	log "github.com/sirupsen/logrus"
)

func RunSyncContractsCron(cfg *config.Config, pool *pgxpool.Pool) {
	ctx := context.Background()

	contractRepo := contract_repo.NewContractRepository(pool)
	contractService := contract.NewContractService(contractRepo)

	if !cfg.Cron.SyncContractsEnabled {
		log.Println("Cron job disabled: fetching contracts")
		return
	}

	log.Println("Cron job started: fetching contracts")

	if err := contractService.FetchContracts(ctx, *cfg); err != nil {
		log.Printf("Error fetching contracts: %v", err)
	}
}
