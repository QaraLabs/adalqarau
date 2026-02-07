package process_super_dumping

import (
	"context"

	"github.com/DACA-Project/daca/src/backend/config"
	serviceconfigrepo "github.com/DACA-Project/daca/src/backend/internal/repository/serviceconfig"
	dumpingrepo "github.com/DACA-Project/daca/src/backend/internal/repository/super_dumping"
	dumping "github.com/DACA-Project/daca/src/backend/internal/service/super_dumping"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
)

func RunProcessDumpingContractsCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	taskCtx, cancel := context.WithTimeout(ctx, config.MaxCronJobTimeout)
	defer cancel()

	dumpingRepo := dumpingrepo.NewDumpingContractsRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	dumpingSvc := dumping.NewDumpingContractsService(
		dumpingRepo,
		nil,
		configRepo,
		nil,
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
