package process_contract_sum_increase

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	contractdiffrepo "github.com/DACA-Project/daca-api/internal/repository/contract_sum_increase"
	serviceconfigrepo "github.com/DACA-Project/daca-api/internal/repository/serviceconfig"
	contract_diff "github.com/DACA-Project/daca-api/internal/service/contract_sum_increase"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

func RunContractDiffCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	taskCtx, cancel := context.WithTimeout(ctx, config.MaxCronJobTimeout)
	defer cancel()

	contractDiffRepo := contractdiffrepo.NewContractDiffRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	contractDiffService := contract_diff.NewContractDiffService(
		contractDiffRepo,
		nil,
		configRepo,
		nil,
		nil,
	)

	if !cfg.Cron.Jobs.ProcessContractDiff.Enabled {
		logger.Error(ctx, "Cron job disabled: processing contracts diff")
		return
	}

	logger.Info(ctx, "Cron job started: processing contracts diff")

	logger.Info(ctx, "Processing contracts diff...")
	if err := contractDiffService.ProcessContractDiffs(taskCtx); err != nil {
		logger.Error(ctx, "Error processing contracts diff", logger.WithError(err))
	}

	logger.Info(ctx, "Cron job completed: Processing contracts diff")
}
