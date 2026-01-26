package cache_warmup

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/config"
	valkeyAdapter "github.com/DACA-Project/daca-api/internal/adapter/valkey"
	"github.com/DACA-Project/daca-api/internal/model/region"
	homerepo "github.com/DACA-Project/daca-api/internal/repository/home"
	"github.com/DACA-Project/daca-api/internal/service/cache"
	homesvc "github.com/DACA-Project/daca-api/internal/service/home"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

const (
	defaultFromYear = 2016
)

// allRegionIDs contains all valid region IDs in Kazakhstan.
var allRegionIDs = []int32{ //nolint:gochecknoglobals // static list of region IDs for cache warmup
	int32(region.Astana),
	int32(region.Almaty),
	int32(region.Shymkent),
	int32(region.Abai),
	int32(region.Akmola),
	int32(region.Aktobe),
	int32(region.AlmatyRegion),
	int32(region.Atyrau),
	int32(region.EastKazakhstan),
	int32(region.Zhambyl),
	int32(region.Jetisu),
	int32(region.WestKazakhstan),
	int32(region.Karaganda),
	int32(region.Kostanay),
	int32(region.Kyzylorda),
	int32(region.Mangystau),
	int32(region.Pavlodar),
	int32(region.NorthKazakhstan),
	int32(region.Turkestan),
	int32(region.Ulytau),
}

func RunCacheWarmupCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	if !cfg.Cron.Jobs.CacheWarmup.Enabled {
		logger.Error(ctx, "Cron job disabled: cache warmup")
		return
	}

	logger.Info(ctx, "Cron job started: cache warmup")

	// Initialize dependencies
	valkeyClient, err := valkeyAdapter.NewClient(ctx, cfg.Valkey)
	if err != nil {
		logger.Error(ctx, "Error creating valkey client", logger.WithError(err))
		return
	}

	cacheService := cache.New(valkeyClient)
	homeRepo := homerepo.NewRepository(pool)
	homeSvc := homesvc.NewService(homeRepo, cacheService)

	currentYear := int32(time.Now().Year())

	// Warm all visualization endpoints
	warmMarketStats(ctx, homeSvc, defaultFromYear, currentYear)
	warmIndicatorsByYear(ctx, homeSvc, defaultFromYear, currentYear)
	warmIndicatorsByRegion(ctx, homeSvc, currentYear)
	warmIndicatorsSummary(ctx, homeSvc, currentYear)
	warmTenderCompetition(ctx, homeSvc, defaultFromYear, currentYear)
	warmTenderDistribution(ctx, homeSvc, currentYear)
	warmHighRiskCobidders(ctx, homeSvc, defaultFromYear, currentYear)
	warmPartnershipByTradeMethod(ctx, homeSvc, defaultFromYear, currentYear)
	warmRegionalTrends(ctx, homeSvc, defaultFromYear, currentYear)

	logger.Info(ctx, "Cron job completed: cache warmup")
}

func warmMarketStats(ctx context.Context, svc *homesvc.Service, fromYear, toYear int32) {
	_, err := svc.GetMarketStatsByYear(ctx, fromYear, toYear)
	if err != nil {
		logger.Warn(ctx, "Failed to warm market stats cache", logger.WithError(err))
	} else {
		logger.Debug(ctx, "Warmed market stats cache")
	}
}

func warmIndicatorsByYear(ctx context.Context, svc *homesvc.Service, fromYear, toYear int32) {
	_, err := svc.GetIndicatorsByYear(ctx, fromYear, toYear, false)
	if err != nil {
		logger.Warn(ctx, "Failed to warm indicators by year cache", logger.WithError(err))
	} else {
		logger.Debug(ctx, "Warmed indicators by year cache")
	}
}

func warmIndicatorsByRegion(ctx context.Context, svc *homesvc.Service, currentYear int32) {
	// Warm with no year filter (all years)
	_, err := svc.GetIndicatorsByRegion(ctx, nil)
	if err != nil {
		logger.Warn(
			ctx,
			"Failed to warm indicators by region cache (all years)",
			logger.WithError(err),
		)
	} else {
		logger.Debug(ctx, "Warmed indicators by region cache (all years)")
	}

	// Warm for current year
	_, err = svc.GetIndicatorsByRegion(ctx, &currentYear)
	if err != nil {
		logger.Warn(
			ctx,
			"Failed to warm indicators by region cache (current year)",
			logger.WithError(err),
		)
	} else {
		logger.Debug(ctx, "Warmed indicators by region cache (current year)")
	}
}

func warmIndicatorsSummary(ctx context.Context, svc *homesvc.Service, currentYear int32) {
	// Warm for all regions (empty filter) - current year
	_, err := svc.GetIndicatorsSummary(ctx, region.Regions{}, currentYear)
	if err != nil {
		logger.Warn(
			ctx,
			"Failed to warm indicators summary cache (current year)",
			logger.WithError(err),
		)
	} else {
		logger.Debug(ctx, "Warmed indicators summary cache (current year)")
	}

	// Warm for all regions - all years (year=0)
	_, err = svc.GetIndicatorsSummary(ctx, region.Regions{}, 0)
	if err != nil {
		logger.Warn(
			ctx,
			"Failed to warm indicators summary cache (all years)",
			logger.WithError(err),
		)
	} else {
		logger.Debug(ctx, "Warmed indicators summary cache (all years)")
	}
}

func warmTenderCompetition(ctx context.Context, svc *homesvc.Service, fromYear, toYear int32) {
	// Warm with all tenders
	_, err := svc.GetTenderCompetitionByYear(ctx, fromYear, toYear, false)
	if err != nil {
		logger.Warn(ctx, "Failed to warm tender competition cache (all)", logger.WithError(err))
	} else {
		logger.Debug(ctx, "Warmed tender competition cache (all)")
	}

	// Warm excluding direct procurement
	_, err = svc.GetTenderCompetitionByYear(ctx, fromYear, toYear, true)
	if err != nil {
		logger.Warn(
			ctx,
			"Failed to warm tender competition cache (excluding direct)",
			logger.WithError(err),
		)
	} else {
		logger.Debug(ctx, "Warmed tender competition cache (excluding direct)")
	}
}

func warmTenderDistribution(ctx context.Context, svc *homesvc.Service, _ int32) {
	const defaultMaxParticipants = 10

	// Warm with no year filter
	_, err := svc.GetTenderParticipantDistribution(ctx, nil, defaultMaxParticipants, false)
	if err != nil {
		logger.Warn(
			ctx,
			"Failed to warm tender distribution cache (all years)",
			logger.WithError(err),
		)
	} else {
		logger.Debug(ctx, "Warmed tender distribution cache (all years)")
	}

	// Warm excluding direct procurement
	_, err = svc.GetTenderParticipantDistribution(ctx, nil, defaultMaxParticipants, true)
	if err != nil {
		logger.Warn(
			ctx,
			"Failed to warm tender distribution cache (excluding direct)",
			logger.WithError(err),
		)
	} else {
		logger.Debug(ctx, "Warmed tender distribution cache (excluding direct)")
	}
}

func warmHighRiskCobidders(ctx context.Context, svc *homesvc.Service, fromYear, toYear int32) {
	const defaultThreshold = 70.0
	const defaultParticipantCount = 2

	_, err := svc.GetHighRiskCobiddersByYear(
		ctx,
		fromYear,
		toYear,
		defaultThreshold,
		defaultParticipantCount,
	)
	if err != nil {
		logger.Warn(ctx, "Failed to warm high risk cobidders cache", logger.WithError(err))
	} else {
		logger.Debug(ctx, "Warmed high risk cobidders cache")
	}
}

func warmPartnershipByTradeMethod(
	ctx context.Context,
	svc *homesvc.Service,
	fromYear, toYear int32,
) {
	_, err := svc.GetPartnershipByTradeMethod(ctx, fromYear, toYear)
	if err != nil {
		logger.Warn(ctx, "Failed to warm partnership by trade method cache", logger.WithError(err))
	} else {
		logger.Debug(ctx, "Warmed partnership by trade method cache")
	}
}

func warmRegionalTrends(ctx context.Context, svc *homesvc.Service, fromYear, toYear int32) {
	for _, regionID := range allRegionIDs {
		_, err := svc.GetIndicatorsByYearAndRegion(ctx, regionID, fromYear, toYear)
		if err != nil {
			logger.Warn(ctx, "Failed to warm regional trends cache",
				logger.WithInt("region_id", int(regionID)),
				logger.WithError(err))
		}
	}
	logger.Debug(ctx, "Warmed regional trends cache for all regions")
}
