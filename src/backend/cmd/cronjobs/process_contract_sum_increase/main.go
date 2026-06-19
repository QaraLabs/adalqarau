//nolint:stylecheck
package process_contract_sum_increase

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contract_diff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RunContractDiffCron(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) error {
	const op = "process_contract_sum_increase.RunContractDiffCron"

	if !cfg.Cron.Jobs.ProcessContractDiff.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing contracts diff", op)
	}

	configRepo := serviceconfigsvc.NewService(pool)
	contractDiffService := contract_diff.NewContractDiffService(
		db.New(pool),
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
