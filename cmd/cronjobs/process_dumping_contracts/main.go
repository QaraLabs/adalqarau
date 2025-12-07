package process_dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	dumpingrepo "github.com/DACA-Project/daca-api/internal/repository/dumping_contracts"
	serviceconfigrepo "github.com/DACA-Project/daca-api/internal/repository/serviceconfig"
	dumping "github.com/DACA-Project/daca-api/internal/service/dumping_contracts"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

func RunProcessDumpingContractsCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	taskCtx, cancel := context.WithTimeout(ctx, config.DefaultCronTimeout)
	defer cancel()

	dumpingRepo := dumpingrepo.NewDumpingContractsRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	dumpingSvc := dumping.NewDumpingContractsService(
		dumpingRepo,
		nil,
		configRepo,
		nil,
	)

	if !cfg.Cron.Jobs.ProcessDumpingContracts.Enabled {
		logger.Error(ctx, "Cron job disabled: processing dumping contracts")
		return
	}

	logger.Info(ctx, "Cron job started: processing dumping contracts")

	logger.Info(ctx, "Processing dumping contracts...")
	if err := dumpingSvc.ProcessDumpingContracts(taskCtx); err != nil {
		logger.Error(ctx, "Error processing dumping contracts", logger.WithError(err))
	}

	logger.Info(ctx, "Cron job completed: Processing dumping contracts")
}
