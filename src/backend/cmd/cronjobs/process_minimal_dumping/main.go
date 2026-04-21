package process_minimal_dumping

import (
	"context"
	"errors"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	minimaldumpingrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/minimal_dumping"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	minimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunProcessMinimalDumpingContractsCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	if err := RunProcessMinimalDumpingContractsCronE(ctx, cfg, pool); err != nil {
		logger.Error(ctx, "Error processing minimal dumping contracts", logger.WithError(err))
	}
}

func RunProcessMinimalDumpingContractsCronE(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) error {
	if !cfg.Cron.Jobs.ProcessMinimalDumpingContracts.Enabled {
		return errors.New("cron job disabled: processing minimal dumping contracts")
	}

	minimalDumpingRepo := minimaldumpingrepo.NewRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	minimalDumpingSvc := minimaldumping.NewMinimalDumpingContractsService(
		minimalDumpingRepo,
		nil,
		configRepo,
		nil,
		nil,
	)

	logger.Info(ctx, "Cron job started: processing minimal dumping contracts")
	if err := minimalDumpingSvc.ProcessMinimalDumpingContracts(ctx); err != nil {
		return err
	}

	logger.Info(ctx, "Cron job completed: Processing minimal dumping contracts")

	return nil
}
