package analytics

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	RefreshRegionalCompanySignals(context.Context) error
	RefreshRegionalCompanyRisk(context.Context) error
	RefreshRegionalCompanyRiskHistory(context.Context) error
	GuardAnalyticsAgainstJointBiddersRecalculation(ctx context.Context) (bool, error)
	HasAnyAnalyticsData(ctx context.Context) (*bool, error)
	RefreshAnalyticsCompanyIndicatorCounts(ctx context.Context) error
	RefreshRoadmapCompanyIndicatorCounts(ctx context.Context) error
	RefreshAnalyticsCompanyIndicatorYearlyCounts(ctx context.Context) error
	RefreshAnalyticsCompanyRiskMonthly(ctx context.Context) error
	RefreshAnalyticsCompanyRiskYearly(ctx context.Context) error
	RefreshAnalyticsIndicatorsByRegion(ctx context.Context, arg db.RefreshAnalyticsIndicatorsByRegionParams) error
	RefreshAnalyticsIndicatorsByYear(ctx context.Context, arg db.RefreshAnalyticsIndicatorsByYearParams) error
	RefreshRoadmapAnalyticsIndicatorsByRegion(ctx context.Context, arg db.RefreshRoadmapAnalyticsIndicatorsByRegionParams) error
	RefreshRoadmapAnalyticsIndicatorsByYear(ctx context.Context, arg db.RefreshRoadmapAnalyticsIndicatorsByYearParams) error
	RefreshAnalyticsMarketStats(ctx context.Context, arg db.RefreshAnalyticsMarketStatsParams) error
	RefreshAnalyticsParticipantDistribution(ctx context.Context, arg db.RefreshAnalyticsParticipantDistributionParams) error
	RefreshAnalyticsPartnershipByTradeMethod(ctx context.Context, arg db.RefreshAnalyticsPartnershipByTradeMethodParams) error
	RefreshAnalyticsRegionalTrends(ctx context.Context, arg db.RefreshAnalyticsRegionalTrendsParams) error
	RefreshAnalyticsTenderCompetition(ctx context.Context, arg db.RefreshAnalyticsTenderCompetitionParams) error
	SetAnalyticsJIT(ctx context.Context, value string) error
	SetAnalyticsStatementTimeout(ctx context.Context, value string) error
	SetAnalyticsWorkMem(ctx context.Context, value string) error
}
