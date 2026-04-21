package process_super_dumping

import (
	"context"
	"errors"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	dumpingrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/super_dumping"
	dumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunProcessDumpingContractsCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	if err := RunProcessDumpingContractsCronE(ctx, cfg, pool); err != nil {
		logger.Error(ctx, "Error processing dumping contracts", logger.WithError(err))
	}
}

func RunProcessDumpingContractsCronE(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) error {
	if !cfg.Cron.Jobs.ProcessDumpingContracts.Enabled {
		return errors.New("cron job disabled: processing dumping contracts")
	}

	dumpingRepo := dumpingrepo.NewDumpingContractsRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	dumpingSvc := dumping.NewDumpingContractsService(
		dumpingRepo,
		nil,
		configRepo,
		nil,
		nil,
	)

	logger.Info(ctx, "Cron job started: processing dumping contracts")
	if err := dumpingSvc.ProcessDumpingContracts(ctx); err != nil {
		return err
	}

	logger.Info(ctx, "Cron job completed: Processing dumping contracts")

	return nil
}
