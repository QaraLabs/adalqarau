package refresh_analytics_cache

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/repository/analytics"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

// RunRefreshAnalyticsCacheCron refreshes all analytics cache tables.
// This should be run periodically (e.g., every 4 hours) to keep visualizations up-to-date.
func RunRefreshAnalyticsCacheCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	taskCtx, cancel := context.WithTimeout(ctx, config.MaxCronJobTimeout)
	defer cancel()

	if !cfg.Cron.Jobs.RefreshAnalyticsCache.Enabled {
		logger.Error(ctx, "Cron job disabled: refresh analytics cache")
		return
	}

	logger.Info(ctx, "Cron job started: refresh analytics cache")

	repo := analytics.NewRepository(pool)

	// Refresh each table with logging
	tables := []struct {
		name    string
		refresh func(context.Context) error
	}{
		{"analytics_market_stats", repo.RefreshMarketStats},
		{"analytics_tender_competition", repo.RefreshTenderCompetition},
		{"analytics_participant_distribution", repo.RefreshParticipantDistribution},
		{"analytics_indicators_by_year", repo.RefreshIndicatorsByYear},
		{"analytics_indicators_by_region", repo.RefreshIndicatorsByRegion},
		{"analytics_high_risk_cobidders", repo.RefreshHighRiskCobidders},
		{"analytics_partnership_by_trade_method", repo.RefreshPartnershipByTradeMethod},
	}

	for _, table := range tables {
		logger.Info(ctx, "Refreshing analytics table", logger.WithString("table", table.name))
		if err := table.refresh(taskCtx); err != nil {
			logger.Error(ctx, "Error refreshing analytics table",
				logger.WithString("table", table.name),
				logger.WithError(err))
			continue
		}
		logger.Info(
			ctx,
			"Successfully refreshed analytics table",
			logger.WithString("table", table.name),
		)
	}

	logger.Info(ctx, "Cron job completed: refresh analytics cache")
}
