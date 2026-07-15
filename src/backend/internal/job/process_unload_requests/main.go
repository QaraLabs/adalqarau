package processunloadrequests

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	unloadexcelbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/unloadexcel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunProcessUnloadRequests(
	ctx context.Context,
	cfg *config.Config,
	deps unloadexcelbootstrap.Dependencies,
) error {
	const op = "process_unload_requests.RunProcessUnloadRequests"

	if !cfg.Cron.Jobs.ProcessUnloadRequests.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing unload requests", op)
	}

	unloadExcelSvc, err := unloadexcelbootstrap.BuildService(ctx, cfg, deps)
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
