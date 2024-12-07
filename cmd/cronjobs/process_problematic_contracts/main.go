package process_problematic_contracts

import (
	"context"
	"database/sql"
	"time"

	"github.com/DACA-Project/daca-api/config"
	problematic_repo "github.com/DACA-Project/daca-api/internal/repository/problematic_contracts"
	problematic_service "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
)

func RunProblematicContractsCron(cfg *config.Config, dbConn *sql.DB) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	contractRepo := problematic_repo.NewProblematicContractRepository(dbConn)
	contractService := problematic_service.NewProblematicContractService(contractRepo, nil)

	if !cfg.Cron.ProcessProblematicContractsEnabled {
		log.Println("Cron job disabled: processing problematic contracts")
		return
	}

	log.Println("Cron job started: processing problematic contracts")

	if err := contractService.IdentifyAndStoreProblematicContracts(ctx); err != nil {
		log.Printf("Error processing problematic contracts: %v", err)
	}

	log.Println("Cron job completed: Processing problematic contracts")
}
