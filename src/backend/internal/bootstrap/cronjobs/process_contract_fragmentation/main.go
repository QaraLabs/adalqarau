package processcontractfragmentation

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	contractfragmentationrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_fragmentation"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	contract_fragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunContractFragmentationCron(
	ctx context.Context,
	cfg *config.Config,
	queries Queries,
) error {
	const op = "process_contract_fragmentation.RunContractFragmentationCron"

	if !cfg.Cron.Jobs.ProcessContractFragmentation.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing contract fragmentation", op)
	}

	logger.Info(ctx, "Cron job started: processing contract fragmentation", "op", op)

	configRepo := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(queries))
	service := contract_fragmentation.NewContractFragmentationService(
		contractfragmentationrepo.NewRepository(queries),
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
