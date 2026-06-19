//nolint:stylecheck
package process_contract_fragmentation

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	contract_fragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RunContractFragmentationCron(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	const op = "process_contract_fragmentation.RunContractFragmentationCron"

	if !cfg.Cron.Jobs.ProcessContractFragmentation.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing contract fragmentation", op)
	}

	logger.Info(ctx, "Cron job started: processing contract fragmentation", "op", op)

	configRepo := serviceconfigsvc.NewService(pool)
	service := contract_fragmentation.NewContractFragmentationService(
		pool,
		nil,
		configRepo,
		nil,
		nil,
	)

	logger.Info(ctx, "Processing contract fragmentation...", "op", op)
	if err := service.ProcessContractFragmentations(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: processing contract fragmentation", "op", op)

	return nil
}
