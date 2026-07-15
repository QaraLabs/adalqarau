package registry

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	collectenstruprices "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/collect_enstru_prices"
)

func maintenanceJobs(cfg *config.Config) []Job {
	return []Job{
		{
			Name:    "cleanup_expired_cache",
			Config:  cfg.Cron.Jobs.CleanupExpiredCache,
			Handler: cleanupExpiredCache,
		},
		{
			Name:   "collect_enstru_prices",
			Config: cfg.Cron.Jobs.CollectEnstruPrices,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return collectenstruprices.RunCollectEnstruPricesCron(ctx, cfg, deps.Queries)
			},
		},
	}
}
