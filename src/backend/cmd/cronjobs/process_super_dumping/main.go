//nolint:stylecheck
package process_super_dumping

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	dumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RunProcessDumpingContractsCron(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	const op = "process_super_dumping.RunProcessDumpingContractsCron"

	if !cfg.Cron.Jobs.ProcessDumpingContracts.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing dumping contracts", op)
	}

	configRepo := serviceconfigsvc.NewService(pool)
	dumpingSvc := dumping.NewDumpingContractsService(
		db.New(pool),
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
