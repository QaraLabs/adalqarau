package process_minimal_dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/config"
	minimal_dumping_repo "github.com/DACA-Project/daca-api/internal/repository/minimal_dumping_contracts"
	minimal_dumping "github.com/DACA-Project/daca-api/internal/service/minimal_dumping_contracts"
	"github.com/DACA-Project/daca-api/internal/tools/database"
)

func RunProcessMinimalDumpingContractsCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	taskCtx, cancel := context.WithTimeout(ctx, config.DefaultCronTimeout)
	defer cancel()

	minimalDumpingRepo := minimal_dumping_repo.NewRepository(pool)
	minimalDumpingSvc := minimal_dumping.NewMinimalDumpingContractsService(
		minimalDumpingRepo,
		nil,
		cfg.Cron.MinimalDumpingPercentageThreshold,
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
