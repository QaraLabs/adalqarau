package process_accelerated_payments

import (
	"context"

	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"

	"github.com/DACA-Project/daca/src/backend/config"
	problematicrepo "github.com/DACA-Project/daca/src/backend/internal/repository/accelerated_payments"
	serviceconfigrepo "github.com/DACA-Project/daca/src/backend/internal/repository/serviceconfig"
	problematicservice "github.com/DACA-Project/daca/src/backend/internal/service/accelerated_payments"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
)

func RunProblematicContractsCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	taskCtx, cancel := context.WithTimeout(ctx, config.MaxCronJobTimeout)
	defer cancel()

	contractRepo := problematicrepo.NewProblematicContractRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	contractService := problematicservice.NewProblematicContractService(
		contractRepo,
		nil,
		configRepo,
		nil,
		nil,
	)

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
