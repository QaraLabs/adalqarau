package registry

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cleanupexportobjects "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/cleanup_export_objects"
	collectenstruprices "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/collect_enstru_prices"
	compareowsjournalshadow "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/compare_ows_journal_shadow"
)

func maintenanceJobs(cfg *config.Config) []Job {
	return []Job{
		{
			Name:    "cleanup_expired_cache",
			Config:  cfg.Cron.Jobs.CleanupExpiredCache,
			Handler: cleanupExpiredCache,
			Queue:   QueueMaintenance,
		},
		{
			Name:   "cleanup_expired_exports",
			Config: cfg.Cron.Jobs.CleanupExpiredExports,
			Queue:  QueueMaintenance,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return cleanupexportobjects.Run(ctx, deps.Logger, cfg, deps.Queries)
			},
		},
		{
			Name:   collectEnstruPricesJob,
			Config: cfg.Cron.Jobs.CollectEnstruPrices,
			Queue:  QueueIngest,
			// Weekly snapshot; that night's analytics build waits for it.
			Nightly: &NightlyStep{Weekday: new(time.Sunday)},
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return collectenstruprices.RunCollectEnstruPricesCron(ctx, deps.Logger, cfg, deps.Queries)
			},
		},
		{
			Name:    "compare_ows_journal_shadow",
			Config:  cfg.Cron.Jobs.CompareOwsJournalShadow,
			Queue:   QueueIngest,
			CatchUp: 6 * time.Hour,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return compareowsjournalshadow.Run(ctx, deps.Logger, cfg, deps.Queries)
			},
		},
	}
}
