package process_partnership_intensity

import (
	"context"

	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"

	"github.com/DACA-Project/daca/src/backend/config"
	pairrepo "github.com/DACA-Project/daca/src/backend/internal/repository/partnership_intensity"
	serviceconfigrepo "github.com/DACA-Project/daca/src/backend/internal/repository/serviceconfig"
	pairservice "github.com/DACA-Project/daca/src/backend/internal/service/partnership_intensity"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
)

func RunProcessPairsCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	taskCtx, cancel := context.WithTimeout(ctx, config.MaxCronJobTimeout)
	defer cancel()

	pairRepo := pairrepo.NewCustomerSupplierPairRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	pairService := pairservice.NewCustomerSupplierPairService(pairRepo, nil, configRepo, nil, nil)

	if !cfg.Cron.Jobs.ProcessPairs.Enabled {
		logger.Error(ctx, "Cron job disabled: processing contracts for customer-supplier pairs")
		return
	}

	logger.Info(ctx, "Cron job started: processing contracts for customer-supplier pairs...")

	logger.Info(ctx, "Processing contracts for customer-supplier pairs...")
	if err := pairService.ProcessContractsForPairs(taskCtx); err != nil {
		logger.Error(
			ctx,
			"Error processing contracts for customer-supplier pairs",
			logger.WithError(err),
		)
	}

	logger.Info(ctx, "Cron job completed: Processing contracts for customer-supplier pairs")
}
