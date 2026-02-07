package process_minimal_dumping

import (
	"context"

	"github.com/DACA-Project/daca/src/backend/config"
	minimaldumpingrepo "github.com/DACA-Project/daca/src/backend/internal/repository/minimal_dumping"
	serviceconfigrepo "github.com/DACA-Project/daca/src/backend/internal/repository/serviceconfig"
	minimaldumping "github.com/DACA-Project/daca/src/backend/internal/service/minimal_dumping"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
)

func RunProcessMinimalDumpingContractsCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	taskCtx, cancel := context.WithTimeout(ctx, config.MaxCronJobTimeout)
	defer cancel()

	minimalDumpingRepo := minimaldumpingrepo.NewRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	minimalDumpingSvc := minimaldumping.NewMinimalDumpingContractsService(
		minimalDumpingRepo,
		nil,
		configRepo,
		nil,
		nil,
	)

	if !cfg.Cron.Jobs.ProcessMinimalDumpingContracts.Enabled {
		logger.Error(ctx, "Cron job disabled: processing minimal dumping contracts")
		return
	}

	logger.Info(ctx, "Cron job started: processing minimal dumping contracts")

	logger.Info(ctx, "Processing minimal dumping contracts...")
	if err := minimalDumpingSvc.ProcessMinimalDumpingContracts(taskCtx); err != nil {
		logger.Error(ctx, "Error processing minimal dumping contracts", logger.WithError(err))
	}

	logger.Info(ctx, "Cron job completed: Processing minimal dumping contracts")
}
