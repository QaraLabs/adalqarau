package processminimaldumping

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	minimaldumpingrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/minimal_dumping"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	minimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunProcessMinimalDumpingContractsCron(
	ctx context.Context,
	cfg *config.Config,
	queries Queries,
) error {
	const op = "process_minimal_dumping.RunProcessMinimalDumpingContractsCron"

	if !cfg.Cron.Jobs.ProcessMinimalDumpingContracts.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing minimal dumping contracts", op)
	}

	configRepo := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(queries))
	minimalDumpingSvc := minimaldumping.NewMinimalDumpingContractsService(
		minimaldumpingrepo.NewRepository(queries),
		nil,
		configRepo,
		nil,
		nil,
	)

	logger.Info(ctx, "Cron job started: processing minimal dumping contracts", "op", op)
	if err := minimalDumpingSvc.ProcessMinimalDumpingContracts(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: Processing minimal dumping contracts", "op", op)

	return nil
}
