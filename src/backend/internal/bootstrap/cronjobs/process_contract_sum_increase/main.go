package processcontractsumincrease

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	contractdiffrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_sum_increase"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	contract_diff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunContractDiffCron(ctx context.Context, cfg *config.Config, queries Queries) error {
	const op = "process_contract_sum_increase.RunContractDiffCron"

	if !cfg.Cron.Jobs.ProcessContractDiff.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing contracts diff", op)
	}

	configRepo := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(queries))
	contractDiffService := contract_diff.NewContractDiffService(
		contractdiffrepo.NewRepository(queries),
		nil,
		configRepo,
		nil,
		nil,
	)

	logger.Info(ctx, "Cron job started: processing contracts diff", "op", op)
	if err := contractDiffService.ProcessContractDiffs(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: Processing contracts diff", "op", op)

	return nil
}
