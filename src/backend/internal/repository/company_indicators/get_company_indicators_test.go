package companyindicators

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/stretchr/testify/assert"
)

func TestAllYearsSkipsSourcesWithoutPublishedSignals(t *testing.T) {
	ctx := t.Context()
	// Any source query would panic: an empty published snapshot needs none.
	repository := NewCompanyIndicatorsRepository(nil)
	key := fmt.Sprintf("%s:%t:%v", companyIndicatorsSummaryCacheKey("123", 0), companyHasAllRegions(ctx), companyRegionIDs(ctx))
	repository.setCompanyIndicatorsSummaryCache(key, &companyindicatorsmodel.IndicatorSummary{})
	rows, err := repository.GetCompanyIndicators(ctx, "123", 0, nil, 20, 0)
	require.NoError(t, err)
	require.Empty(t, rows)
}

func TestIndicatorCountFromSummary_AllIndicatorTypes(t *testing.T) {
	t.Parallel()

	summary := &companyindicatorsmodel.IndicatorSummary{
		TotalCount:                   100,
		DumpingContractsCount:        11,
		MinimalDumpingContractsCount: 12,
		ContractDiffCount:            13,
		ContractFragmentationCount:   14,
		CustomerSupplierPairCount:    15,
		ProblematicContractsCount:    16,
		FrequentCobiddersCount:       17,
		AnomalousPricesCount:         18,
		SeasonalYearEndSpikeCount:    19,
		DuplicatePlanCostsCount:      20,
		UnitQuantityAnomaliesCount:   21,
		IndicatorStats: []companyindicatorsmodel.IndicatorSummaryStat{
			{IndicatorType: companyindicatorsmodel.IndicatorDirectAwardConcentration, TotalCount: 22, SelectedYearCount: 23},
			{IndicatorType: companyindicatorsmodel.IndicatorRepeatedNeed, TotalCount: 24, SelectedYearCount: 25},
			{IndicatorType: companyindicatorsmodel.IndicatorMultiSupplierFragmentation, TotalCount: 26, SelectedYearCount: 27},
			{IndicatorType: companyindicatorsmodel.IndicatorPaymentWithoutAct, TotalCount: 28, SelectedYearCount: 29},
			{IndicatorType: companyindicatorsmodel.IndicatorSharedSupplierContacts, TotalCount: 30, SelectedYearCount: 31},
			{IndicatorType: companyindicatorsmodel.IndicatorAnomalousPrepayment, TotalCount: 32, SelectedYearCount: 33},
		},
	}

	tests := []struct {
		name          string
		indicatorType companyindicatorsmodel.IndicatorType
		wantAggregate int32
		wantYear      int32
	}{
		{name: "unspecified", indicatorType: companyindicatorsmodel.IndicatorUnspecified, wantAggregate: 100, wantYear: 100},
		{name: "all", indicatorType: companyindicatorsmodel.IndicatorAll, wantAggregate: 100, wantYear: 100},
		{name: "super dumping", indicatorType: companyindicatorsmodel.IndicatorSuperDumping, wantAggregate: 11, wantYear: 11},
		{name: "minimal dumping", indicatorType: companyindicatorsmodel.IndicatorMinimalDumping, wantAggregate: 12, wantYear: 12},
		{name: "contract sum increase", indicatorType: companyindicatorsmodel.IndicatorContractSumIncrease, wantAggregate: 13, wantYear: 13},
		{name: "contract fragmentation", indicatorType: companyindicatorsmodel.IndicatorContractFragmentation, wantAggregate: 14, wantYear: 14},
		{name: "partnership intensity", indicatorType: companyindicatorsmodel.IndicatorPartnershipIntensity, wantAggregate: 15, wantYear: 15},
		{name: "accelerated payments", indicatorType: companyindicatorsmodel.IndicatorAcceleratedPayments, wantAggregate: 16, wantYear: 16},
		{name: "joint bidders", indicatorType: companyindicatorsmodel.IndicatorJointBidders, wantAggregate: 17, wantYear: 17},
		{name: "anomalous prices", indicatorType: companyindicatorsmodel.IndicatorAnomalousPrices, wantAggregate: 18, wantYear: 18},
		{name: "seasonal year end spike", indicatorType: companyindicatorsmodel.IndicatorSeasonalYearEndSpike, wantAggregate: 19, wantYear: 19},
		{name: "duplicate plan costs", indicatorType: companyindicatorsmodel.IndicatorDuplicatePlanCosts, wantAggregate: 20, wantYear: 20},
		{name: "unit quantity anomalies", indicatorType: companyindicatorsmodel.IndicatorUnitQuantityAnomalies, wantAggregate: 21, wantYear: 21},
		{name: "direct award concentration", indicatorType: companyindicatorsmodel.IndicatorDirectAwardConcentration, wantAggregate: 22, wantYear: 23},
		{name: "repeated need", indicatorType: companyindicatorsmodel.IndicatorRepeatedNeed, wantAggregate: 24, wantYear: 25},
		{name: "multi supplier fragmentation", indicatorType: companyindicatorsmodel.IndicatorMultiSupplierFragmentation, wantAggregate: 26, wantYear: 27},
		{name: "payment without act", indicatorType: companyindicatorsmodel.IndicatorPaymentWithoutAct, wantAggregate: 28, wantYear: 29},
		{name: "shared supplier contacts", indicatorType: companyindicatorsmodel.IndicatorSharedSupplierContacts, wantAggregate: 30, wantYear: 31},
		{name: "anomalous prepayment", indicatorType: companyindicatorsmodel.IndicatorAnomalousPrepayment, wantAggregate: 32, wantYear: 33},
		{name: "unknown", indicatorType: companyindicatorsmodel.IndicatorType("unknown"), wantAggregate: 0, wantYear: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.wantAggregate, indicatorCountFromSummary(summary, tt.indicatorType, 0))
			assert.Equal(t, tt.wantYear, indicatorCountFromSummary(summary, tt.indicatorType, 2025))
		})
	}
}

func TestIndicatorCountFromSummary_RoadmapIndicatorMissingFromStats(t *testing.T) {
	t.Parallel()

	summary := &companyindicatorsmodel.IndicatorSummary{}

	assert.Zero(t, indicatorCountFromSummary(
		summary,
		companyindicatorsmodel.IndicatorDirectAwardConcentration,
		0,
	))
	assert.Zero(t, indicatorCountFromSummary(
		summary,
		companyindicatorsmodel.IndicatorDirectAwardConcentration,
		2025,
	))
}

func TestCompanyAppearancesPageOrdersYearsBeforePagination(t *testing.T) {
	type appearance = companyindicatorsmodel.IndicatorAppearance
	sources := [][]appearance{
		{{ID: 2, Year: 2026}, {ID: 4, Year: 2024}, {ID: 5, Year: 2023}},
		{{ID: 1, Year: 2026}, {ID: 3, Year: 2025}, {ID: 6, Year: 2022}},
	}
	fetchers := make([]indicatorFetcher, 0, len(sources))
	for _, source := range sources {
		fetchers = append(fetchers, indicatorFetcher{fetch: func(_ context.Context, bin string, year int32, limit, offset uint64) ([]appearance, error) {
			assert.Equal(t, "123", bin)
			assert.Zero(t, year)
			assert.Zero(t, offset)
			if limit == 0 {
				return source, nil
			}
			return source[:min(uint64(len(source)), limit)], nil
		}})
	}
	for _, test := range []struct {
		limit, offset uint64
		ids           []int64
	}{
		{2, 0, []int64{1, 2}}, {2, 2, []int64{3, 4}}, {2, 4, []int64{5, 6}}, {2, 6, nil},
		{0, 0, []int64{1, 2, 3, 4, 5, 6}},
	} {
		rows, err := fetchCompanyAppearancesPage(t.Context(), "123", 0, test.limit, test.offset, fetchers)
		require.NoError(t, err)
		var ids []int64
		for _, row := range rows {
			ids = append(ids, row.ID)
		}
		assert.Equal(t, test.ids, ids)
	}
}
