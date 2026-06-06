package process_minimal_dumping

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	minimaldumpingrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/minimal_dumping"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	minimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RunProcessMinimalDumpingContractsCron(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	const op = "process_minimal_dumping.RunProcessMinimalDumpingContractsCron"

	if !cfg.Cron.Jobs.ProcessMinimalDumpingContracts.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing minimal dumping contracts", op)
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

	logger.Info(ctx, "Cron job started: processing minimal dumping contracts", "op", op)
	if err := minimalDumpingSvc.ProcessMinimalDumpingContracts(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: Processing minimal dumping contracts", "op", op)

	return nil
}
