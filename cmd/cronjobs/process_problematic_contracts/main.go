package process_problematic_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/config"
	problematic_repo "github.com/DACA-Project/daca-api/internal/repository/problematic_contracts"
	problematic_service "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	"github.com/DACA-Project/daca-api/internal/tools/database"
)

func RunProblematicContractsCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	taskCtx, cancel := context.WithTimeout(ctx, config.DefaultCronTimeout)
	defer cancel()

	contractRepo := problematic_repo.NewProblematicContractRepository(pool)
	contractService := problematic_service.NewProblematicContractService(contractRepo, nil, nil)

	if !cfg.Cron.Jobs.ProcessProblematicContracts.Enabled {
		logger.Error(ctx, "Cron job disabled: processing problematic contracts")
		return
	}

	logger.Info(ctx, "Cron job started: processing problematic contracts")

	if err := contractService.ProcessProblematicContracts(taskCtx); err != nil {
		logger.Error(ctx, "Error processing problematic contracts", logger.WithError(err))
	}

	logger.Info(ctx, "Cron job completed: Processing problematic contracts")
}
