package argus

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	argusadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/argus"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	homemodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	homerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/home"
	homeservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
)

// Projections of the home page and the visualizations, routed by the name of
// the Argus step that computes them.
const (
	ModuleMarketStats              = "market_stats"
	ModuleTenderCompetition        = "tender_competition"
	ModulePartnershipByTradeMethod = "partnership_by_trade_method"
	ModuleIndicatorCounts          = "indicator_counts"
)

var homeProjectionModules = []string{
	ModuleMarketStats,
	ModuleTenderCompetition,
	ModulePartnershipByTradeMethod,
	ModuleIndicatorCounts,
}

// homeRouted reads each projection from Argus when its module is routed and
// from PostgreSQL otherwise. The regional reads combine signal counts with
// market statistics, so they move only when both modules do. PostgreSQL
// keeps the region names, the graphs, the company names, the analytics
// freshness, and the groups of four joint bidders, which Argus does not
// compute.
type homeRouted struct {
	*homerepo.Repository
	routed map[string]bool
	reads  *argusadapter.HomeReads
}

// HomeRepository returns the repository the home service reads through:
// postgres itself when none of the home modules is routed. The high-risk
// co-bidder counts follow the joint-bidders module, whose groups they count.
func HomeRepository(
	cfg *config.Config,
	client *argusadapter.Client,
	postgres *homerepo.Repository,
) homeservice.Repository {
	routedModules := make(map[string]bool)
	for _, module := range append(homeProjectionModules, ModuleJointBidders) {
		if routed(cfg, client, module) {
			routedModules[module] = true
		}
	}
	if len(routedModules) == 0 {
		return postgres
	}
	return homeRouted{Repository: postgres, routed: routedModules, reads: client.HomeReads()}
}

func (r homeRouted) regional() bool {
	return r.routed[ModuleIndicatorCounts] && r.routed[ModuleMarketStats]
}

func (r homeRouted) GetIndicatorsSummary(
	ctx context.Context,
	regions region.Regions,
	year int32,
) ([]homemodel.IndicatorSummary, error) {
	if r.routed[ModuleIndicatorCounts] {
		return r.reads.GetIndicatorsSummary(ctx, regions, year)
	}
	return r.Repository.GetIndicatorsSummary(ctx, regions, year)
}

func (r homeRouted) GetVisualizationIndicatorsSummary(ctx context.Context, year int32) ([]homemodel.IndicatorSummary, error) {
	if r.routed[ModuleIndicatorCounts] {
		return r.reads.GetVisualizationIndicatorsSummary(ctx, year)
	}
	return r.Repository.GetVisualizationIndicatorsSummary(ctx, year)
}

func (r homeRouted) GetAvailableYears(ctx context.Context) ([]int32, error) {
	if r.routed[ModuleIndicatorCounts] {
		return r.reads.GetAvailableYears(ctx)
	}
	return r.Repository.GetAvailableYears(ctx)
}

func (r homeRouted) GetIndicatorsByYear(ctx context.Context, fromYear, toYear int32) ([]homemodel.IndicatorYearData, error) {
	if r.routed[ModuleIndicatorCounts] {
		return r.reads.GetIndicatorsByYear(ctx, fromYear, toYear)
	}
	return r.Repository.GetIndicatorsByYear(ctx, fromYear, toYear)
}

func (r homeRouted) GetProtectedIndicatorsByYear(
	ctx context.Context,
	fromYear, toYear int32,
	allowedIndicatorIDs []string,
) ([]homemodel.IndicatorYearData, error) {
	if r.routed[ModuleIndicatorCounts] {
		return r.reads.GetProtectedIndicatorsByYear(ctx, fromYear, toYear, allowedIndicatorIDs)
	}
	return r.Repository.GetProtectedIndicatorsByYear(ctx, fromYear, toYear, allowedIndicatorIDs)
}

// GetIndicatorsByRegion leaves a missing or non-positive year to PostgreSQL:
// the API rejects both, and for the latter PostgreSQL sums every year and
// takes an arbitrary year's contract count, which has no exact equivalent.
func (r homeRouted) GetIndicatorsByRegion(ctx context.Context, year *int32) ([]homemodel.RegionIndicatorData, error) {
	if !r.regional() || year == nil || *year <= 0 {
		return r.Repository.GetIndicatorsByRegion(ctx, year)
	}
	regions, err := r.ListRegions(ctx)
	if err != nil {
		return nil, err
	}
	return r.reads.GetIndicatorsByRegion(ctx, *year, regions)
}

func (r homeRouted) GetMarketStatsByYear(ctx context.Context, fromYear, toYear int32) (*homemodel.MarketStatsResult, error) {
	if r.routed[ModuleMarketStats] {
		return r.reads.GetMarketStatsByYear(ctx, fromYear, toYear)
	}
	return r.Repository.GetMarketStatsByYear(ctx, fromYear, toYear)
}

func (r homeRouted) GetTenderCompetitionByYear(
	ctx context.Context,
	fromYear, toYear int32,
	excludeDirectProcurement bool,
) ([]homemodel.TenderCompetitionYearStats, error) {
	if r.routed[ModuleTenderCompetition] {
		return r.reads.GetTenderCompetitionByYear(ctx, fromYear, toYear, excludeDirectProcurement)
	}
	return r.Repository.GetTenderCompetitionByYear(ctx, fromYear, toYear, excludeDirectProcurement)
}

func (r homeRouted) GetTenderParticipantDistribution(
	ctx context.Context,
	year *int32,
	maxParticipants int32,
	excludeDirectProcurement bool,
) (*homemodel.TenderParticipantDistributionResult, error) {
	if r.routed[ModuleTenderCompetition] {
		return r.reads.GetTenderParticipantDistribution(ctx, year, maxParticipants, excludeDirectProcurement)
	}
	return r.Repository.GetTenderParticipantDistribution(ctx, year, maxParticipants, excludeDirectProcurement)
}

func (r homeRouted) GetHighRiskCobiddersByYear(
	ctx context.Context,
	fromYear, toYear int32,
	threshold float64,
	participantCount int32,
) ([]homemodel.HighRiskCobiddersYearStats, error) {
	if r.routed[ModuleJointBidders] && participantCount != analysis.ParticipantCountQuadruples {
		return r.reads.GetHighRiskCobiddersByYear(ctx, fromYear, toYear, threshold, participantCount)
	}
	return r.Repository.GetHighRiskCobiddersByYear(ctx, fromYear, toYear, threshold, participantCount)
}

func (r homeRouted) GetPartnershipByTradeMethod(
	ctx context.Context,
	fromYear, toYear int32,
) (*homemodel.PartnershipByTradeMethodResult, error) {
	if r.routed[ModulePartnershipByTradeMethod] {
		return r.reads.GetPartnershipByTradeMethod(ctx, fromYear, toYear)
	}
	return r.Repository.GetPartnershipByTradeMethod(ctx, fromYear, toYear)
}

func (r homeRouted) GetIndicatorsByYearAndRegion(
	ctx context.Context,
	regionID int32,
	fromYear, toYear int32,
) (*homemodel.RegionalTrendsResult, error) {
	if r.regional() {
		return r.reads.GetIndicatorsByYearAndRegion(ctx, regionID, fromYear, toYear)
	}
	return r.Repository.GetIndicatorsByYearAndRegion(ctx, regionID, fromYear, toYear)
}
