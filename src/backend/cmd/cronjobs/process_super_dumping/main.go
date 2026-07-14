package processsuperdumping

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	dumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunProcessDumpingContractsCron(
	ctx context.Context,
	cfg *config.Config,
	queries Queries,
) error {
	const op = "process_super_dumping.RunProcessDumpingContractsCron"

	if !cfg.Cron.Jobs.ProcessDumpingContracts.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing dumping contracts", op)
	}

	configRepo := serviceconfigsvc.NewService(queries)
	dumpingSvc := dumping.NewDumpingContractsService(
		queries,
		nil,
		configRepo,
		nil,
		nil,
	)

	logger.Info(ctx, "Cron job started: processing dumping contracts", "op", op)
	if err := dumpingSvc.ProcessDumpingContracts(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: Processing dumping contracts", "op", op)

	return nil
}
