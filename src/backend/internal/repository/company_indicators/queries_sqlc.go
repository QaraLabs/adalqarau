package companyindicators

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	SearchCompaniesByExactBinGlobal(context.Context, db.SearchCompaniesByExactBinGlobalParams) ([]db.SearchCompaniesByExactBinGlobalRow, error)
	SearchCompaniesByBinPrefixGlobal(context.Context, db.SearchCompaniesByBinPrefixGlobalParams) ([]db.SearchCompaniesByBinPrefixGlobalRow, error)
	SearchCompaniesByNameGlobal(context.Context, db.SearchCompaniesByNameGlobalParams) ([]db.SearchCompaniesByNameGlobalRow, error)
	ListTopCompaniesByCountNoExclusionsGlobal(context.Context, db.ListTopCompaniesByCountNoExclusionsGlobalParams) ([]db.ListTopCompaniesByCountNoExclusionsGlobalRow, error)
	ListTopCompaniesByCountWithoutContractSumIncreaseGlobal(context.Context, db.ListTopCompaniesByCountWithoutContractSumIncreaseGlobalParams) ([]db.ListTopCompaniesByCountWithoutContractSumIncreaseGlobalRow, error)
	ListTopCompaniesByCountGlobal(context.Context, db.ListTopCompaniesByCountGlobalParams) ([]db.ListTopCompaniesByCountGlobalRow, error)
	ListTopCompaniesByRiskGlobal(context.Context, db.ListTopCompaniesByRiskGlobalParams) ([]db.ListTopCompaniesByRiskGlobalRow, error)

	ListRegionalCompanyIndicatorCounts(context.Context, db.ListRegionalCompanyIndicatorCountsParams) ([]db.ListRegionalCompanyIndicatorCountsRow, error)
	GetRegionalCompanyRiskSummary(context.Context, db.GetRegionalCompanyRiskSummaryParams) (db.GetRegionalCompanyRiskSummaryRow, error)
	ListRegionalCompanyRiskTrend(context.Context, db.ListRegionalCompanyRiskTrendParams) ([]db.ListRegionalCompanyRiskTrendRow, error)
	GetCachedCompanyRiskSummary(ctx context.Context, bin string) (db.GetCachedCompanyRiskSummaryRow, error)
	GetCompanyIndicatorAcceleratedPaymentsAppearances(ctx context.Context, arg db.GetCompanyIndicatorAcceleratedPaymentsAppearancesParams) ([]db.GetCompanyIndicatorAcceleratedPaymentsAppearancesRow, error)
	GetCompanyIndicatorAggregateCounts(ctx context.Context, bin string) (db.GetCompanyIndicatorAggregateCountsRow, error)
	GetCompanyIndicatorAnomalousPricesAppearances(ctx context.Context, arg db.GetCompanyIndicatorAnomalousPricesAppearancesParams) ([]db.GetCompanyIndicatorAnomalousPricesAppearancesRow, error)
	GetCompanyIndicatorContractDiffAppearances(ctx context.Context, arg db.GetCompanyIndicatorContractDiffAppearancesParams) ([]db.GetCompanyIndicatorContractDiffAppearancesRow, error)
	GetCompanyIndicatorContractFragmentationAppearances(ctx context.Context, arg db.GetCompanyIndicatorContractFragmentationAppearancesParams) ([]db.GetCompanyIndicatorContractFragmentationAppearancesRow, error)
	GetCompanyIndicatorJointBidderPairsAppearances(ctx context.Context, arg db.GetCompanyIndicatorJointBidderPairsAppearancesParams) ([]db.GetCompanyIndicatorJointBidderPairsAppearancesRow, error)
	GetCompanyIndicatorJointBidderTriplesAppearances(ctx context.Context, arg db.GetCompanyIndicatorJointBidderTriplesAppearancesParams) ([]db.GetCompanyIndicatorJointBidderTriplesAppearancesRow, error)
	GetCompanyIndicatorMinimalDumpingAppearances(ctx context.Context, arg db.GetCompanyIndicatorMinimalDumpingAppearancesParams) ([]db.GetCompanyIndicatorMinimalDumpingAppearancesRow, error)
	GetCompanyIndicatorPartnershipIntensityAppearances(ctx context.Context, arg db.GetCompanyIndicatorPartnershipIntensityAppearancesParams) ([]db.GetCompanyIndicatorPartnershipIntensityAppearancesRow, error)
	GetCompanyIndicatorSuperDumpingAppearances(ctx context.Context, arg db.GetCompanyIndicatorSuperDumpingAppearancesParams) ([]db.GetCompanyIndicatorSuperDumpingAppearancesRow, error)
	AddCompanyReportRequester(ctx context.Context, arg db.AddCompanyReportRequesterParams) (int64, error)
	GetDailyCompanyReport(ctx context.Context, arg db.GetDailyCompanyReportParams) (db.GetDailyCompanyReportRow, error)

	GetLastCompanyIndicatorsUpdatedAt(ctx context.Context) (pgtype.Timestamptz, error)
	GetProjectedCompanyRiskSummary(ctx context.Context, arg db.GetProjectedCompanyRiskSummaryParams) (db.GetProjectedCompanyRiskSummaryRow, error)
	ListAccessibleAdminGatedIndicators(ctx context.Context, arg db.ListAccessibleAdminGatedIndicatorsParams) ([]string, error)
	ListActiveStandaloneIndicatorCounts(ctx context.Context, arg db.ListActiveStandaloneIndicatorCountsParams) ([]db.ListActiveStandaloneIndicatorCountsRow, error)
	ListRoadmapCompanyAppearances(ctx context.Context, arg db.ListRoadmapCompanyAppearancesParams) ([]db.ListRoadmapCompanyAppearancesRow, error)
	ListCachedCompanyRiskTrend(ctx context.Context, bin string) ([]db.ListCachedCompanyRiskTrendRow, error)
	ListCompanyIndicatorYearlyCounts(ctx context.Context, bin string) ([]db.ListCompanyIndicatorYearlyCountsRow, error)
	ListCompanyFilterYears(ctx context.Context) ([]int32, error)
	ListCompanyRiskMaterializedViewStatus(ctx context.Context, arg db.ListCompanyRiskMaterializedViewStatusParams) ([]db.ListCompanyRiskMaterializedViewStatusRow, error)
	ListDuplicatePlanCostsAppearances(ctx context.Context, arg db.ListDuplicatePlanCostsAppearancesParams) ([]db.ListDuplicatePlanCostsAppearancesRow, error)
	ListProjectedCompanyRiskTrend(ctx context.Context, arg db.ListProjectedCompanyRiskTrendParams) ([]db.ListProjectedCompanyRiskTrendRow, error)
	ListSeasonalYearEndSpikeAppearances(ctx context.Context, arg db.ListSeasonalYearEndSpikeAppearancesParams) ([]db.ListSeasonalYearEndSpikeAppearancesRow, error)
	ListTopCompaniesByCount(ctx context.Context, arg db.ListTopCompaniesByCountParams) ([]db.ListTopCompaniesByCountRow, error)
	ListTopCompaniesByCountNoExclusions(ctx context.Context, arg db.ListTopCompaniesByCountNoExclusionsParams) ([]db.ListTopCompaniesByCountNoExclusionsRow, error)
	ListTopCompaniesByCountWithoutContractSumIncrease(ctx context.Context, arg db.ListTopCompaniesByCountWithoutContractSumIncreaseParams) ([]db.ListTopCompaniesByCountWithoutContractSumIncreaseRow, error)
	ListTopCompaniesByRisk(ctx context.Context, arg db.ListTopCompaniesByRiskParams) ([]db.ListTopCompaniesByRiskRow, error)
	ListUnitQuantityAnomalyAppearances(ctx context.Context, arg db.ListUnitQuantityAnomalyAppearancesParams) ([]db.ListUnitQuantityAnomalyAppearancesRow, error)
	ListUserCompanyReports(ctx context.Context, createdBy string) ([]db.ListUserCompanyReportsRow, error)
	SearchCompaniesByBinPrefix(ctx context.Context, arg db.SearchCompaniesByBinPrefixParams) ([]db.SearchCompaniesByBinPrefixRow, error)
	SearchCompaniesByExactBin(ctx context.Context, arg db.SearchCompaniesByExactBinParams) ([]db.SearchCompaniesByExactBinRow, error)
	SearchCompaniesByName(ctx context.Context, arg db.SearchCompaniesByNameParams) ([]db.SearchCompaniesByNameRow, error)
	UpsertDailyCompanyReport(ctx context.Context, arg db.UpsertDailyCompanyReportParams) error
}
