package process_contract_sum_increase

import (
	"context"
	"errors"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	contractdiffrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_sum_increase"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	contract_diff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunContractDiffCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	if err := RunContractDiffCronE(ctx, cfg, pool); err != nil {
		logger.Error(ctx, "Error processing contracts diff", logger.WithError(err))
	}
}

func RunContractDiffCronE(ctx context.Context, cfg *config.Config, pool database.DBPool) error {
	if !cfg.Cron.Jobs.ProcessContractDiff.Enabled {
		return errors.New("cron job disabled: processing contracts diff")
	}

	contractDiffRepo := contractdiffrepo.NewContractDiffRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	contractDiffService := contract_diff.NewContractDiffService(
		contractDiffRepo,
		nil,
		configRepo,
		nil,
		nil,
	)

	logger.Info(ctx, "Cron job started: processing contracts diff")
	if err := contractDiffService.ProcessContractDiffs(ctx); err != nil {
		return err
	}

	logger.Info(ctx, "Cron job completed: Processing contracts diff")

	return nil
}
