package process_problematic_contracts

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/config"
	problematic_repo "github.com/DACA-Project/daca-api/internal/repository/problematic_contracts"
	problematic_service "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	"github.com/jackc/pgx/v5/pgxpool"
	log "github.com/sirupsen/logrus"
)

func RunProblematicContractsCron(cfg *config.Config, pool *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	contractRepo := problematic_repo.NewProblematicContractRepository(pool)
	contractService := problematic_service.NewProblematicContractService(contractRepo, nil)

	if !cfg.Cron.ProcessProblematicContractsEnabled {
		log.Errorf("Cron job disabled: processing problematic contracts")
		return
	}

	log.Println("Cron job started: processing problematic contracts")

	if err := contractService.ProcessProblematicContracts(ctx); err != nil {
		log.Errorf("Error processing problematic contracts: %v", err)
	}

	log.Println("Cron job completed: Processing problematic contracts")
}
