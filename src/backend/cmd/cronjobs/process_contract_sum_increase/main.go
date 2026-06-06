package process_contract_sum_increase

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	contractdiffrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_sum_increase"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	contract_diff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RunContractDiffCron(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) error {
	const op = "process_contract_sum_increase.RunContractDiffCron"

	if !cfg.Cron.Jobs.ProcessContractDiff.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing contracts diff", op)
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

	logger.Info(ctx, "Cron job started: processing contracts diff", "op", op)
	if err := contractDiffService.ProcessContractDiffs(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: Processing contracts diff", "op", op)

	return nil
}
