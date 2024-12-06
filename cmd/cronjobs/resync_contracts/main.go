package resync_contracts

import (
	"context"
	"database/sql"

	"github.com/DACA-Project/daca-api/config"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	contract_service "github.com/DACA-Project/daca-api/internal/service/contract"
	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
)

func RunResyncContractsCron(cfg *config.Config, dbConn *sql.DB) {
	ctx := context.Background()

	contractRepo := contract_repo.NewContractRepository(dbConn)
	contractService := contract_service.NewContractService(contractRepo, nil)

	if !cfg.Cron.ResyncContractEnabled {
		log.Println("Cron job disabled: resync contracts")
		return
	}

	log.Println("Cron job started: resync contracts")

	if err := contractService.ResyncContracts(ctx, *cfg); err != nil {
		log.Printf("Error resync contracts: %v", err)
	}
}
