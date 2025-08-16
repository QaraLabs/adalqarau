package process_contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/config"
	contract_diff_repo "github.com/DACA-Project/daca-api/internal/repository/contract_diff"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
	"github.com/DACA-Project/daca-api/internal/tools/database"
)

func RunContractDiffCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	taskCtx, cancel := context.WithTimeout(ctx, config.DefaultCronTimeout)
	defer cancel()

	contractDiffRepo := contract_diff_repo.NewContractDiffRepository(pool)
	contractDiffService := contract_diff.NewContractDiffService(contractDiffRepo, nil, nil)

	if !cfg.Cron.Jobs.ProcessContractDiff.Enabled {
		logger.Error(ctx, "Cron job disabled: processing contracts diff")
		return
	}

	logger.Info(ctx, "Cron job started: processing contracts diff")

	logger.Info(ctx, "Processing contracts diff...")
	if err := contractDiffService.ProcessContractDiffs(taskCtx, *cfg); err != nil {
		logger.Error(ctx, "Error processing contracts diff", logger.WithError(err))
	}

	logger.Info(ctx, "Cron job completed: Processing contracts diff")
}
