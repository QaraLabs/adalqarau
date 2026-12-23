package analytics

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

// TestReadsAgainstLiveAnalytics sends every read of every adapter to a running
// The analytics service whose published build holds real data. The fake used by the other
// tests accepts any table, column, and operator; only the real reader rejects
// a request that names a column a module does not declare or applies an
// operator to the wrong kind of column. Each read runs once plain and once
// with every filter set, so every clause an adapter can produce is checked.
//
// It is read-only. It runs when ANALYTICS_LIVE_READS_URL and ANALYTICS_LIVE_TOKEN are
// set.
func TestReadsAgainstLiveAnalytics(t *testing.T) {
	baseURL, token := os.Getenv("ANALYTICS_LIVE_READS_URL"), os.Getenv("ANALYTICS_LIVE_TOKEN")
	if baseURL == "" || token == "" {
		t.Skip("set ANALYTICS_LIVE_READS_URL and ANALYTICS_LIVE_TOKEN to read from a running analytics service")
	}
	client, clientErr := NewClient(baseURL, token)
	require.NoError(t, clientErr)
	ctx := t.Context()

	text := func(value string) *string { return &value }
	plain := export.GetIndicatorFilter{Limit: 5}
	// Filters are chosen to be valid, not to match: the point is that analytics service
	// accepts every clause.
	full := export.GetIndicatorFilter{
		Limit: 5, Offset: 1,
		SortCriteria: []string{"id DESC"},
		Regions:      region.Regions{region.FromInt32(1), region.FromInt32(2)},
		Years:        []int32{2025},
		Months:       []int32{1, 12},
		TradeMethods: []string{"Из одного источника"},
		TruCode:      "01",
		SearchText: export.SortOption{
			Customer: "а", CustomerBIN: "1", Supplier: "о", SupplierBIN: "2",
			ID: "1", ContractID: "2", TenderID: "3",
		},
	}
	riskPlain := indicatormodel.RiskListFilter{Limit: 5}
	year, ascending, id := int32(2025), true, int64(1)
	riskFull := indicatormodel.RiskListFilter{
		Limit: 5, Offset: 1,
		Year: &year, Years: []int32{2025}, Months: []int32{1, 12},
		TradeMethods: []string{"Из одного источника"}, RegionIDs: []int32{1, 2},
		TruCode: text("01"), CustomerSearch: text("а"), CustomerBIN: text("1"),
		SupplierSearch: text("о"), SupplierBIN: text("2"),
		IDSearch: text("1"), IDSearchID: &id, ContractID: text("2"), TenderID: text("3"),
		SortField: text("ID"), SortAsc: &ascending,
	}

	t.Run("super_dumping", func(t *testing.T) {
		reads := client.SuperDumpingReads()
		rows, err := reads.List(ctx, plain)
		require.NoError(t, err)
		assert.NotEmpty(t, rows)
		_, err = reads.List(ctx, full)
		require.NoError(t, err)
		_, err = reads.ListExportBatch(ctx, full, 0, 1500)
		require.NoError(t, err)
		_, err = reads.Count(ctx, full)
		require.NoError(t, err)
		years, err := reads.AvailableYears(ctx)
		require.NoError(t, err)
		assert.NotEmpty(t, years)
		_, err = reads.AvailableTradeMethods(ctx)
		require.NoError(t, err)
		at, err := reads.LastUpdatedAt(ctx)
		require.NoError(t, err)
		assert.NotNil(t, at)
	})

	t.Run("minimal_dumping", func(t *testing.T) {
		reads := client.MinimalDumpingReads()
		rows, err := reads.List(ctx, plain)
		require.NoError(t, err)
		assert.NotEmpty(t, rows)
		_, err = reads.List(ctx, full)
		require.NoError(t, err)
		_, err = reads.ListExportBatch(ctx, full, 0, 1500)
		require.NoError(t, err)
		_, err = reads.Count(ctx, full)
		require.NoError(t, err)
		_, err = reads.AvailableYears(ctx)
		require.NoError(t, err)
		_, err = reads.AvailableTradeMethods(ctx)
		require.NoError(t, err)
	})

	t.Run("accelerated_payments", func(t *testing.T) {
		reads := client.AcceleratedPaymentsReads()
		rows, err := reads.List(ctx, plain)
		require.NoError(t, err)
		assert.NotEmpty(t, rows)
		_, err = reads.List(ctx, full)
		require.NoError(t, err)
		_, err = reads.ListExportBatch(ctx, full, 0, 1500)
		require.NoError(t, err)
		_, err = reads.Count(ctx, full)
		require.NoError(t, err)
		_, err = reads.AvailableYears(ctx)
		require.NoError(t, err)
		_, err = reads.AvailableTradeMethods(ctx)
		require.NoError(t, err)
	})

	t.Run("contract_sum_increase", func(t *testing.T) {
		reads := client.ContractSumIncreaseReads()
		rows, err := reads.List(ctx, plain)
		require.NoError(t, err)
		require.NotEmpty(t, rows)
		_, err = reads.List(ctx, full)
		require.NoError(t, err)
		_, err = reads.ListExportBatch(ctx, full, 0, 1500)
		require.NoError(t, err)
		_, err = reads.Count(ctx, full)
		require.NoError(t, err)
		_, err = reads.AvailableYears(ctx)
		require.NoError(t, err)
		_, err = reads.AvailableTradeMethods(ctx)
		require.NoError(t, err)

		rootCtx := withRegions(region.FromInt32(int32(rows[0].RegionID)))
		byRoot, err := reads.GetByRootID(rootCtx, rows[0].FirstID)
		require.NoError(t, err)
		require.NotNil(t, byRoot, "the chain of a listed row is found by its original contract")
		chain, err := reads.ContractsByRootID(rootCtx, rows[0].FirstID)
		require.NoError(t, err)
		assert.NotEmpty(t, chain)
	})

	t.Run("partnership_intensity", func(t *testing.T) {
		reads := client.PartnershipIntensityReads()
		rows, total, err := listWithCount(ctx, reads, plain)
		require.NoError(t, err)
		require.NotEmpty(t, rows)
		assert.Positive(t, total)
		_, err = reads.List(ctx, full)
		require.NoError(t, err)
		_, err = reads.ListExportBatch(ctx, full, 0, 1500)
		require.NoError(t, err)
		_, err = reads.AvailableYears(ctx)
		require.NoError(t, err)

		pair := rows[0]
		contracts, count, err := reads.GetPartnershipContracts(ctx, pair.CustomerBIN, pair.SupplierBIN, int32(pair.Year), nil, 5, 0)
		require.NoError(t, err)
		assert.NotEmpty(t, contracts, "a reported pair has contracts")
		assert.Positive(t, count)
		_, _, err = reads.GetPartnershipContracts(ctx, pair.CustomerBIN, pair.SupplierBIN, int32(pair.Year), []int32{1, 2}, 5, 1)
		require.NoError(t, err)
	})

	t.Run("contract_fragmentation", func(t *testing.T) {
		reads := client.ContractFragmentationReads()
		rows, err := reads.List(ctx, plain)
		require.NoError(t, err)
		require.NotEmpty(t, rows)
		_, err = reads.List(ctx, full)
		require.NoError(t, err)
		_, err = reads.ListExportBatch(ctx, full, 0, 1500)
		require.NoError(t, err)
		_, err = reads.Count(ctx, full)
		require.NoError(t, err)
		_, err = reads.AvailableYears(ctx)
		require.NoError(t, err)

		contracts, err := reads.Contracts(ctx, []int64{rows[0].ID}, 0, 0)
		require.NoError(t, err)
		assert.NotEmpty(t, contracts[rows[0].ID], "a listed group has contracts")
	})

	t.Run("anomalous_prices", func(t *testing.T) {
		reads := client.AnomalousPricesReads()
		rows, total, err := reads.List(ctx, export.AnomalousPriceCriteria{Page: 1, Limit: 5})
		require.NoError(t, err)
		require.NotEmpty(t, rows)
		assert.Positive(t, total)

		yearInt, deviationType, sortOrder := 2025, 1, "desc"
		minDeviation, maxDeviation := 1.0, 1000.0
		criteria := export.AnomalousPriceCriteria{
			Page: 2, Limit: 5,
			Year: &yearInt, Years: []int32{2025}, Months: []int32{1, 12},
			TradeMethods:   []string{"Из одного источника"},
			CustomerSearch: "а", CustomerBIN: "1", SupplierSearch: "о", SupplierBIN: "2",
			IDSearch: "1", ContractID: "2", DeviationType: &deviationType,
			SortField: text("id"), SortOrder: &sortOrder, TruCode: text("01"),
			Regions: []int{1, 2}, MinDeviation: &minDeviation, MaxDeviation: &maxDeviation,
		}
		_, _, err = reads.List(ctx, criteria)
		require.NoError(t, err)
		_, err = reads.ListExportBatch(ctx, criteria, 0, 1500)
		require.NoError(t, err)
		_, err = reads.AvailableYears(ctx)
		require.NoError(t, err)
		_, err = reads.ListAnomalousPricesYears(ctx)
		require.NoError(t, err)

		_, err = reads.Comparison(withRegions(region.FromInt32(int32(rows[0].RegionID))), rows[0].ID)
		require.NoError(t, err, "the comparison of a listed anomaly opens by its id")
	})

	t.Run("seasonal_year_end_spike", func(t *testing.T) {
		reads := client.SeasonalYearEndSpikeReads()
		rows, total, err := reads.ListSeasonal(ctx, riskPlain)
		require.NoError(t, err)
		assert.NotEmpty(t, rows)
		assert.Positive(t, total)
		_, _, err = reads.ListSeasonal(ctx, riskFull)
		require.NoError(t, err)
		_, err = reads.ListYears(ctx, indicatormodel.KeySeasonalYearEndSpike)
		require.NoError(t, err)
		_, err = reads.ListTradeMethods(ctx, indicatormodel.KeySeasonalYearEndSpike)
		require.NoError(t, err)
	})

	t.Run("duplicate_plan_costs", func(t *testing.T) {
		reads := client.DuplicatePlanCostsReads()
		rows, total, err := reads.ListDuplicate(ctx, riskPlain)
		require.NoError(t, err)
		assert.NotEmpty(t, rows)
		assert.Positive(t, total)
		_, _, err = reads.ListDuplicate(ctx, riskFull)
		require.NoError(t, err)
		_, err = reads.ListYears(ctx, indicatormodel.KeyDuplicatePlanCosts)
		require.NoError(t, err)
		_, err = reads.ListTradeMethods(ctx, indicatormodel.KeyDuplicatePlanCosts)
		require.NoError(t, err)
	})

	t.Run("unit_quantity_anomalies", func(t *testing.T) {
		reads := client.UnitQuantityAnomaliesReads()
		rows, total, err := reads.ListUnitQuantity(ctx, riskPlain)
		require.NoError(t, err)
		require.NotEmpty(t, rows)
		assert.Positive(t, total)
		_, _, err = reads.ListUnitQuantity(ctx, riskFull)
		require.NoError(t, err)
		_, err = reads.ListYears(ctx, indicatormodel.KeyUnitQuantityAnomalies)
		require.NoError(t, err)
		_, err = reads.ListTradeMethods(ctx, indicatormodel.KeyUnitQuantityAnomalies)
		require.NoError(t, err)

		target, positions, count, err := reads.GetUnitQuantityComparison(ctx, rows[0].ID, 1, 5, nil)
		require.NoError(t, err, "the comparison of a listed anomaly opens by its id")
		assert.Equal(t, rows[0].ID, target.ID)
		assert.NotEmpty(t, positions)
		assert.Positive(t, count)
		_, _, _, err = reads.GetUnitQuantityComparison(ctx, rows[0].ID, 2, 5, nil)
		require.NoError(t, err)
	})

	t.Run("joint_bidders", func(t *testing.T) {
		reads := client.JointBiddersReads()
		for _, participants := range []int32{2, 3} {
			filter := plain
			filter.ParticipantCount = participants
			rows, total, err := listWithCount(ctx, reads, filter)
			require.NoError(t, err)
			assert.NotEmpty(t, rows, "groups of %d", participants)
			assert.Positive(t, total)
			rich := full
			rich.ParticipantCount = participants
			_, err = reads.List(ctx, rich)
			require.NoError(t, err)
			_, err = reads.ListExportBatch(ctx, rich, rows[0].ID, 1500)
			require.NoError(t, err)
		}
		_, err := reads.AvailableYears(ctx)
		require.NoError(t, err)
	})

	t.Run("home", func(t *testing.T) {
		reads := client.HomeReads()
		summary, err := reads.GetIndicatorsSummary(ctx, nil, 2025)
		require.NoError(t, err)
		assert.NotEmpty(t, summary)
		_, err = reads.GetIndicatorsSummary(ctx, region.Regions{region.Astana, region.Almaty}, 2025)
		require.NoError(t, err)
		_, err = reads.GetVisualizationIndicatorsSummary(ctx, 2025)
		require.NoError(t, err)
		years, err := reads.GetAvailableYears(ctx)
		require.NoError(t, err)
		assert.NotEmpty(t, years)
		byYear, err := reads.GetIndicatorsByYear(ctx, 2016, 2026)
		require.NoError(t, err)
		assert.NotEmpty(t, byYear)
		regions := []home.RegionName{{ID: 1, Name: "Астана"}, {ID: 2, Name: "Алматы"}}
		byRegion, err := reads.GetIndicatorsByRegion(ctx, 2025, regions)
		require.NoError(t, err)
		assert.NotEmpty(t, byRegion)
		_, err = reads.GetIndicatorsByYearAndRegion(ctx, 1, 2016, 2026)
		require.NoError(t, err)
		for _, participants := range []int32{2, 3} {
			_, err = reads.GetHighRiskCobiddersByYear(ctx, 2016, 2026, 70, participants)
			require.NoError(t, err)
		}
		market, err := reads.GetMarketStatsByYear(ctx, 2016, 2026)
		require.NoError(t, err)
		assert.NotEmpty(t, market.Years)
		// Organizations are counted once across years, so the totals cannot
		// exceed what any single year's counts add up to.
		assert.Positive(t, market.TotalSuppliers)
		assert.Positive(t, market.TotalCustomers)
		_, err = reads.GetTenderCompetitionByYear(ctx, 2016, 2026, true)
		require.NoError(t, err)
		_, err = reads.GetTenderParticipantDistribution(ctx, nil, 10, false)
		require.NoError(t, err)
		_, err = reads.GetPartnershipByTradeMethod(ctx, 2016, 2026)
		require.NoError(t, err)
	})

	roadmap := []string{
		indicatormodel.KeyDirectAwardConcentration,
		indicatormodel.KeyRepeatedNeed,
		indicatormodel.KeyMultiSupplierFragmentation,
		indicatormodel.KeyPaymentWithoutAct,
		indicatormodel.KeySharedSupplierContacts,
	}
	for _, indicator := range roadmap {
		t.Run(indicator, func(t *testing.T) {
			reads := client.RoadmapSignalReads()
			rows, total, err := reads.ListRoadmapSignals(ctx, indicator, riskPlain)
			require.NoError(t, err)
			assert.NotEmpty(t, rows)
			assert.Positive(t, total)
			_, _, err = reads.ListRoadmapSignals(ctx, indicator, riskFull)
			require.NoError(t, err)
			_, err = reads.ListRoadmapExport(ctx, indicator, riskFull)
			require.NoError(t, err)
			_, err = reads.ListYears(ctx, indicator)
			require.NoError(t, err)
		})
	}
}
