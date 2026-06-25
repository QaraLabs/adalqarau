//nolint:stylecheck
package process_unload_requests

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	unloadexcelwiring "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel/wiring"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RunProcessUnloadRequests(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	const op = "process_unload_requests.RunProcessUnloadRequests"

	if !cfg.Cron.Jobs.ProcessUnloadRequests.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing unload requests", op)
	}

	unloadExcelSvc, err := unloadexcelwiring.BuildService(ctx, cfg, pool)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job started: processing unload requests", "op", op)

	if err = unloadExcelSvc.ProcessUnloadRequests(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: processing unload requests", "op", op)

	return nil
}
