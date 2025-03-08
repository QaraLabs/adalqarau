package resync_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/jackc/pgx/v5/pgxpool"
	log "github.com/sirupsen/logrus"
)

func RunResyncContractsCron(cfg *config.Config, pool *pgxpool.Pool) {
	ctx := context.Background()

	contractRepo := contract_repo.NewContractRepository(pool)
	contractService := contract.NewContractService(contractRepo)

	if !cfg.Cron.ResyncContractEnabled {
		log.Println("Cron job disabled: resync contracts")
		return
	}

	log.Println("Cron job started: resync contracts")

	if err := contractService.ResyncContracts(ctx, *cfg); err != nil {
		log.Printf("Error resync contracts: %v", err)
	}
}
