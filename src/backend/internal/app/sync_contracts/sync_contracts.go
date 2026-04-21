package sync_contracts

import (
	"context"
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
	syncUntil := time.Now().UTC()
	syncFrom := syncUntil.Add(-syncWindow)

	logger.Info(ctx, "Starting incremental contract sync",
		logger.WithString("from", syncFrom.Format(time.RFC3339)),
		logger.WithString("to", syncUntil.Format(time.RFC3339)))

	return service.FetchContractsForDateRange(ctx, *cfg, syncFrom, syncUntil)
}
