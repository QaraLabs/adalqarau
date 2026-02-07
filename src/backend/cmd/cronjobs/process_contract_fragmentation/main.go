package process_contract_fragmentation

import (
	"context"

	"github.com/DACA-Project/daca/src/backend/config"
	fragmentationrepo "github.com/DACA-Project/daca/src/backend/internal/repository/contract_fragmentation"
	serviceconfigrepo "github.com/DACA-Project/daca/src/backend/internal/repository/serviceconfig"
	contract_fragmentation "github.com/DACA-Project/daca/src/backend/internal/service/contract_fragmentation"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
)

func RunContractFragmentationCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	taskCtx, cancel := context.WithTimeout(ctx, config.MaxCronJobTimeout)
	defer cancel()

	if !cfg.Cron.Jobs.ProcessContractFragmentation.Enabled {
		logger.Error(ctx, "Cron job disabled: processing contract fragmentation")
		return
	}

	logger.Info(ctx, "Cron job started: processing contract fragmentation")

	repo := fragmentationrepo.NewRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	service := contract_fragmentation.NewContractFragmentationService(
		repo,
		nil,
		configRepo,
		nil,
		nil,
	)

	logger.Info(ctx, "Processing contract fragmentation...")
	if err := service.ProcessContractFragmentations(taskCtx); err != nil {
		logger.Error(ctx, "Error processing contract fragmentation", logger.WithError(err))
	}

	logger.Info(ctx, "Cron job completed: processing contract fragmentation")
}
