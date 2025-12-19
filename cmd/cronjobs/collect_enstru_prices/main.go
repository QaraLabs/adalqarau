package collect_enstru_prices

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/adapter/goszakup"
	"github.com/DACA-Project/daca-api/internal/repository/enstru_price_data"
	"github.com/DACA-Project/daca-api/internal/service/enstru_price_collector"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

func RunCollectEnstruPricesCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	taskCtx, cancel := context.WithTimeout(ctx, config.DefaultCronTimeout)
	defer cancel()

	if !cfg.Cron.Jobs.CollectEnstruPrices.Enabled {
		logger.Error(ctx, "Cron job disabled: collecting ENSTRU prices")
		return
	}

	logger.Info(ctx, "Cron job started: collecting ENSTRU prices")

	// Initialize components
	repo := enstru_price_data.NewRepository(pool)
	client := goszakup.NewClient()
	svc := enstru_price_collector.NewService(repo, client)

	// Get last processed offset from cron_info
	offset, err := repo.GetLastProcessedOffset(taskCtx)
	if err != nil {
		logger.Error(ctx, "Error getting last processed offset", logger.WithError(err))
		return
	}

	logger.Info(ctx, "Starting from offset", "offset", offset)

	// Process batch with offset from cron_info (for incremental collection)
	processed, err := svc.CollectPrices(taskCtx, int(offset))
	if err != nil {
		logger.Error(ctx, "Error collecting ENSTRU prices", logger.WithError(err))
		return
	}

	// Update offset in cron_info for next run
	if processed > 0 {
		newOffset := offset + int64(processed)
		if updateErr := repo.UpdateLastProcessedOffset(taskCtx, newOffset); updateErr != nil {
			logger.Error(ctx, "Error updating last processed offset", logger.WithError(updateErr))
			return
		}
		logger.Info(ctx, "Updated offset", "old_offset", offset, "new_offset", newOffset)
	}

	logger.Info(ctx, "Cron job completed: collecting ENSTRU prices", "processed", processed)
}
