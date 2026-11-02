package registry

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	analyticsbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/analytics"
	buildanalytics "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/build_analytics"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
)

const (
	collectEnstruPricesJob = "collect_enstru_prices"
	analyticsBuildJob      = "build_analytics"
)

// analysisJobs is the computation of the nightly pipeline. Every indicator is
// computed in the analytics service, so the pipeline is one build, after that night's
// reference prices when they are collected.
func analysisJobs(cfg *config.Config) []Job {
	return []Job{{
		Name:   analyticsBuildJob,
		Config: cfg.Cron.Jobs.BuildAnalytics,
		Queue:  QueueAnalysis,
		// Every fact the analytics service holds arrives through ingestion, which bumps the
		// ingestion generation, so unchanged inputs mean an unchanged build.
		Nightly: &NightlyStep{After: []string{collectEnstruPricesJob}, SkipUnchanged: true},
		Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			client, err := analyticsbootstrap.Connect(cfg)
			if err != nil {
				return err
			}
			if err = buildanalytics.Run(
				ctx,
				cfg,
				client,
				serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(deps.Queries)),
				deps.ScheduledAt,
			); err != nil {
				return err
			}
			// The API caches indicator reads for an hour; a published build
			// replaces what they show.
			reads := cache.New(deps.Logger, postgreskv.NewClient(deps.Queries))
			for _, name := range cache.IndicatorNamespaces {
				reads.InvalidateIndicator(ctx, name)
			}
			return nil
		},
	}}
}
