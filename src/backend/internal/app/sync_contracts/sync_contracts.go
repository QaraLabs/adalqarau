package sync_contracts

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const syncWindow = 24 * time.Hour

func RunSyncContractsOnce(
	ctx context.Context,
	cfg *config.Config,
	service *contract.Service,
) error {
	const op = "sync_contracts.RunSyncContractsOnce"

	syncUntil := time.Now().UTC()
	syncFrom := syncUntil.Add(-syncWindow)

	logger.Info(ctx, "Starting incremental contract sync",
		slog.String("op", op),
		slog.String("from", syncFrom.Format(time.RFC3339)),
		slog.String("to", syncUntil.Format(time.RFC3339)))

	if err := service.FetchContractsForDateRange(ctx, *cfg, syncFrom, syncUntil); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
