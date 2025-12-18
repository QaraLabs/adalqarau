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

	// Process batch with offset from config (for incremental collection)
	offset := 0
	if err := svc.CollectPrices(taskCtx, offset); err != nil {
		logger.Error(ctx, "Error collecting ENSTRU prices", logger.WithError(err))
		return
	}

	logger.Info(ctx, "Cron job completed: collecting ENSTRU prices")
}
