package registry

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cleanupexportobjects "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/cleanup_export_objects"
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
			Name:   "cleanup_expired_exports",
			Config: cfg.Cron.Jobs.CleanupExpiredExports,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return cleanupexportobjects.Run(ctx, cfg, deps.Queries)
			},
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
