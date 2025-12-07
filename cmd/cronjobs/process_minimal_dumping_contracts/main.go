package process_minimal_dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	minimaldumpingrepo "github.com/DACA-Project/daca-api/internal/repository/minimal_dumping_contracts"
	serviceconfigrepo "github.com/DACA-Project/daca-api/internal/repository/serviceconfig"
	minimaldumping "github.com/DACA-Project/daca-api/internal/service/minimal_dumping_contracts"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

func RunProcessMinimalDumpingContractsCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	taskCtx, cancel := context.WithTimeout(ctx, config.DefaultCronTimeout)
	defer cancel()

	minimalDumpingRepo := minimaldumpingrepo.NewRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	minimalDumpingSvc := minimaldumping.NewMinimalDumpingContractsService(
		minimalDumpingRepo,
		nil,
		configRepo,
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
