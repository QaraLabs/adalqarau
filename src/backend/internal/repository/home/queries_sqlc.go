package home

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CountHomeAllTasks(ctx context.Context, arg db.CountHomeAllTasksParams) (int64, error)
	GetAnalyticsLastUpdatedAt(ctx context.Context) (pgtype.Timestamptz, error)
	GetHomeRegionContractsCount(ctx context.Context, regionID int32) (int64, error)
	GetHomeRegionContractsCountByYear(ctx context.Context, arg db.GetHomeRegionContractsCountByYearParams) (int64, error)
	ListHomeAllTasks(ctx context.Context, arg db.ListHomeAllTasksParams) ([]db.ListHomeAllTasksRow, error)
	ListHomeAvailableYears(ctx context.Context) ([]int32, error)
	ListHomeCompanyNames(ctx context.Context, bins []string) ([]db.ListHomeCompanyNamesRow, error)
	ListHomeHighRiskCobidderPairs(ctx context.Context, arg db.ListHomeHighRiskCobidderPairsParams) ([]db.ListHomeHighRiskCobidderPairsRow, error)
	ListHomeHighRiskCobidderQuadruples(ctx context.Context, arg db.ListHomeHighRiskCobidderQuadruplesParams) ([]db.ListHomeHighRiskCobidderQuadruplesRow, error)
	ListHomeHighRiskCobidderTriples(ctx context.Context, arg db.ListHomeHighRiskCobidderTriplesParams) ([]db.ListHomeHighRiskCobidderTriplesRow, error)
	ListHomeIndicatorAnalyticsUpdatedAt(ctx context.Context, indicators []string) ([]db.ListHomeIndicatorAnalyticsUpdatedAtRow, error)
	ListHomeIndicatorStatusCounts(ctx context.Context, arg db.ListHomeIndicatorStatusCountsParams) ([]db.ListHomeIndicatorStatusCountsRow, error)
	ListHomeIndicatorsByRegion(ctx context.Context, year int32) ([]db.ListHomeIndicatorsByRegionRow, error)
	ListHomeIndicatorsByYear(ctx context.Context, arg db.ListHomeIndicatorsByYearParams) ([]db.ListHomeIndicatorsByYearRow, error)
	ListHomeJointBiddersGraphEdges(ctx context.Context, arg db.ListHomeJointBiddersGraphEdgesParams) ([]db.ListHomeJointBiddersGraphEdgesRow, error)
	ListHomeMarketStats(ctx context.Context, arg db.ListHomeMarketStatsParams) ([]db.ListHomeMarketStatsRow, error)
	ListHomeMyActivity(ctx context.Context, arg db.ListHomeMyActivityParams) ([]db.ListHomeMyActivityRow, error)
	ListHomeMyTasks(ctx context.Context, arg db.ListHomeMyTasksParams) ([]db.ListHomeMyTasksRow, error)
	ListHomeParticipantDistribution(ctx context.Context, excludeDirectProcurement bool) ([]db.ListHomeParticipantDistributionRow, error)
	ListHomePartnershipByTradeMethod(ctx context.Context, arg db.ListHomePartnershipByTradeMethodParams) ([]db.ListHomePartnershipByTradeMethodRow, error)
	ListHomePartnershipGraphEdges(ctx context.Context, arg db.ListHomePartnershipGraphEdgesParams) ([]db.ListHomePartnershipGraphEdgesRow, error)
	ListHomeRecentDecisions(ctx context.Context, arg db.ListHomeRecentDecisionsParams) ([]db.IndicatorEvent, error)
	ListHomeRegionalIndicatorCounts(ctx context.Context, arg db.ListHomeRegionalIndicatorCountsParams) ([]db.ListHomeRegionalIndicatorCountsRow, error)
	ListHomeRegionalTrends(ctx context.Context, arg db.ListHomeRegionalTrendsParams) ([]db.ListHomeRegionalTrendsRow, error)
	ListHomeRegions(ctx context.Context) ([]db.ListHomeRegionsRow, error)
	ListHomeTeamActivity(ctx context.Context, arg db.ListHomeTeamActivityParams) ([]db.ListHomeTeamActivityRow, error)
	ListHomeTenderCompetition(ctx context.Context, arg db.ListHomeTenderCompetitionParams) ([]db.ListHomeTenderCompetitionRow, error)
	ListPendingHomeIndicatorsForRegion(ctx context.Context, arg db.ListPendingHomeIndicatorsForRegionParams) ([]db.ListPendingHomeIndicatorsForRegionRow, error)
}
