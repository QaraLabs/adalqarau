package analytics

import (
	"cmp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

func TestPartnershipByTradeMethodGroupsRowsByMethod(t *testing.T) {
	t.Parallel()
	row := func(method, kk string, year, count int64) *analyticsv1.Row {
		return &analyticsv1.Row{Cells: []*analyticsv1.Cell{textCell(method), textCell(kk), integerCell(year), integerCell(count)}}
	}
	fake := &fakeAnalytics{
		columns: []string{"trade_method", "trade_method_kk", "fin_year", "pair_count"},
		rows: []*analyticsv1.Row{
			row("A", "", 2024, 1), row("A", "a", 2025, 2),
			row("B", "b", 2025, 3),
			row("C", "c", 2024, 4), row("C", "c", 2025, 5),
		},
	}
	result, err := newTestClient(t, fake).HomeReads().GetPartnershipByTradeMethod(t.Context(), 2024, 2025)
	require.NoError(t, err)

	assert.Equal(t, "partnership_by_trade_method", fake.queries[0].GetTable())
	assert.True(t, fake.queries[0].GetScope().GetAllRegions(), "the projection is country-wide")
	assert.Equal(t, []analyticsv1.Operator{analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL},
		[]analyticsv1.Operator{fake.queries[0].GetWhere()[0].GetAnyOf()[0].GetOp(), fake.queries[0].GetWhere()[1].GetAnyOf()[0].GetOp()})
	assert.Equal(t, []string{"A", "B", "C"}, result.AvailableTradeMethods)
	assert.Equal(t, []home.TradeMethodPartnershipData{
		{TradeMethod: "A", TradeMethodKk: "a", Years: []home.PartnershipYearData{{Year: 2024, Count: 1}, {Year: 2025, Count: 2}}},
		{TradeMethod: "B", TradeMethodKk: "b", Years: []home.PartnershipYearData{{Year: 2025, Count: 3}}},
		{TradeMethod: "C", TradeMethodKk: "c", Years: []home.PartnershipYearData{{Year: 2024, Count: 4}, {Year: 2025, Count: 5}}},
	}, result.TradeMethods)
}

func TestTenderCompetitionFiltersDirectProcurement(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{
		columns: []string{"fin_year", "avg_participants", "total_tenders"},
		rows:    []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{integerCell(2025), numberCell(2.5), integerCell(10)}}},
	}
	result, err := newTestClient(t, fake).HomeReads().GetTenderCompetitionByYear(t.Context(), 2016, 2026, true)
	require.NoError(t, err)

	flag := clause(t, fake.queries[0].GetWhere(), "exclude_direct_procurement").GetAnyOf()[0]
	assert.True(t, flag.GetValues()[0].GetFlag())
	assert.Equal(t, []home.TenderCompetitionYearStats{{Year: 2025, AvgParticipants: 2.5, TotalTenders: 10}}, result)
}

// matching keeps the rows that meet every clause of a request, for the
// operators the home reads use, so the tests check the conditions as well as
// the mapping.
func matching(rows tableRows, where []*analyticsv1.Clause) tableRows {
	meets := func(row map[string]*analyticsv1.Cell, condition *analyticsv1.Condition) bool {
		cell := row[condition.GetColumn()]
		for _, value := range condition.GetValues() {
			var compared int
			switch {
			case value.GetFlag() || cell.GetFlag():
				if value.GetFlag() != cell.GetFlag() {
					compared = 1
				}
			case value.GetText() != "" || cell.GetText() != "":
				compared = strings.Compare(cell.GetText(), value.GetText())
			case value.GetNumber() != 0 || cell.GetNumber() != 0:
				compared = cmp.Compare(cell.GetNumber(), value.GetNumber())
			default:
				compared = cmp.Compare(cell.GetInteger(), value.GetInteger())
			}
			switch condition.GetOp() {
			case analyticsv1.Operator_OPERATOR_IN:
				if compared == 0 {
					return true
				}
			case analyticsv1.Operator_OPERATOR_GREATER:
				return compared > 0
			case analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL:
				return compared >= 0
			case analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL:
				return compared <= 0
			default:
				panic("operator not handled by the test: " + condition.GetOp().String())
			}
		}
		return false
	}
	var kept tableRows
	for _, row := range rows {
		if !slices.ContainsFunc(where, func(clause *analyticsv1.Clause) bool {
			return !slices.ContainsFunc(clause.GetAnyOf(), func(c *analyticsv1.Condition) bool { return meets(row, c) })
		}) {
			kept = append(kept, row)
		}
	}
	return kept
}

// filteringFake answers every query with the rows of its table that match
// the query's conditions.
func filteringFake(tables map[string]tableRows) *tablesFake {
	return &tablesFake{answer: func(request *analyticsv1.QueryRequest) tableRows {
		return matching(tables[request.GetTable()], request.GetWhere())
	}}
}

func countRow(indicator string, year int64, regionID int64, count int64) map[string]*analyticsv1.Cell {
	row := map[string]*analyticsv1.Cell{
		"indicator": textCell(indicator), "year": integerCell(year), "signal_count": integerCell(count),
	}
	if regionID >= 0 {
		row["region_id"] = integerCell(regionID)
	}
	return row
}

func trendRow(regionID, year, contracts int64) map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		"region_id": integerCell(regionID), "fin_year": integerCell(year),
		"contracts_count": integerCell(contracts), "contracts_10m_count": integerCell(contracts / 2),
		"direct_contracts_count": integerCell(1), "items_100k_count": integerCell(2), "unique_pairs_count": integerCell(3),
	}
}

func TestIndicatorsSummaryCountsCountryOrCallerRegions(t *testing.T) {
	t.Parallel()
	publishedAt := time.Date(2026, 10, 14, 3, 0, 0, 0, time.UTC)
	tables := map[string]tableRows{
		indicatorCountsByYearTable: {
			countRow(indicatormodel.ContractSumIncrease, 2025, -1, 10),
			countRow(indicatormodel.SuperDumping, 2024, -1, 4),
			countRow(indicatormodel.JointBidders, 2025, -1, 6),
		},
		indicatorCountsByRegionTable: {
			countRow(indicatormodel.JointBidders, 2025, 1, 6),
			countRow(indicatormodel.ContractSumIncrease, 2025, 1, 3),
			countRow(indicatormodel.ContractSumIncrease, 2025, 2, 5),
			countRow(indicatormodel.ContractSumIncrease, 2025, 3, 2),
		},
	}
	tests := []struct {
		name    string
		regions region.Regions
		table   string
		want    int64
	}{
		{name: "every region reads the country", regions: nil, table: indicatorCountsByYearTable, want: 10},
		{name: "regions are summed", regions: region.Regions{region.Astana, region.Almaty}, table: indicatorCountsByRegionTable, want: 8},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			fake := filteringFake(tables)
			fake.publishedAt = timestamppb.New(publishedAt)
			summaries, err := newTablesClient(t, fake).HomeReads().GetIndicatorsSummary(t.Context(), test.regions, 2025)
			require.NoError(t, err)

			gotTables := make([]string, 0, len(fake.queries))
			for _, q := range fake.queries {
				gotTables = append(gotTables, q.GetTable())
			}
			assert.Contains(t, gotTables, test.table)
			definitions := home.DashboardIndicators()
			require.Len(t, summaries, len(definitions))
			// Every catalog indicator has a yearly count, so every one is
			// on the overview.
			require.Len(t, definitions, len(home.IndicatorCatalog()))
			for position, summary := range summaries {
				assert.Equal(t, definitions[position].Indicator, summary.Indicator, "catalog order")
				assert.Equal(t, definitions[position].Route, summary.Route)
				switch summary.Indicator {
				case indicatormodel.ContractSumIncrease:
					assert.Equal(t, test.want, summary.Total)
				case indicatormodel.JointBidders:
					assert.Equal(t, int64(6), summary.Total)
				default:
					assert.Zero(t, summary.Total)
				}
				// Only indicators the build has signals of, in any year,
				// carry the publication time.
				hasSignals := summary.Indicator == indicatormodel.ContractSumIncrease || summary.Indicator == indicatormodel.SuperDumping ||
					summary.Indicator == indicatormodel.JointBidders
				if assert.Equal(t, hasSignals, summary.LastUpdated != nil, summary.Indicator) && hasSignals {
					assert.True(t, publishedAt.Equal(*summary.LastUpdated))
				}
			}
		})
	}
}

// One direct-award signal of contracts in both regions has a count in each,
// but the indicator's list shows a reader of both regions one signal.
func TestIndicatorsSummaryCountsADirectAwardSignalOfTwoRegionsOnce(t *testing.T) {
	t.Parallel()
	fake := filteringFake(map[string]tableRows{
		indicatorCountsByRegionTable: {
			countRow(indicatormodel.DirectAwardConcentration, 2025, 1, 1),
			countRow(indicatormodel.DirectAwardConcentration, 2025, 2, 1),
		},
		"direct_award_concentration": {
			{"id": integerCell(7), "fin_year": integerCell(2025)},
			{"id": integerCell(8), "fin_year": integerCell(2024)},
		},
	})
	summaries, err := newTablesClient(t, fake).HomeReads().
		GetIndicatorsSummary(t.Context(), region.Regions{region.Astana, region.Almaty}, 2025)
	require.NoError(t, err)

	position := slices.IndexFunc(summaries, func(summary home.IndicatorSummary) bool {
		return summary.Indicator == indicatormodel.DirectAwardConcentration
	})
	require.GreaterOrEqual(t, position, 0)
	assert.Equal(t, int64(1), summaries[position].Total)
	for _, query := range fake.queries {
		if query.GetTable() == "direct_award_concentration" {
			assert.Equal(t, []int32{1, 2}, query.GetScope().GetAllowed().GetRegionIds())
		}
	}
}

// A contacts signal has a count in every region where its supplier holds a
// contract, so a reader of two regions must not see it twice. A region where
// only another member of the group holds one does not report the signal.
func TestIndicatorsSummaryCountsASharedContactSignalOfTwoRegionsOnce(t *testing.T) {
	t.Parallel()
	place := func(id, year int64, own bool) map[string]*analyticsv1.Cell {
		return map[string]*analyticsv1.Cell{
			"id": integerCell(id), "year": integerCell(year),
			"supplier_present": {Kind: &analyticsv1.Cell_Flag{Flag: own}},
		}
	}
	fake := filteringFake(map[string]tableRows{
		indicatorCountsByRegionTable: {
			countRow(indicatormodel.SharedSupplierContacts, 2025, 1, 1),
			countRow(indicatormodel.SharedSupplierContacts, 2025, 2, 2),
		},
		"shared_supplier_contact_dimensions": {
			place(7, 2025, true), place(7, 2025, true), place(8, 2025, true),
			place(9, 2025, false), place(10, 2024, true),
		},
	})
	summaries, err := newTablesClient(t, fake).HomeReads().
		GetIndicatorsSummary(t.Context(), region.Regions{region.Astana, region.Almaty}, 2025)
	require.NoError(t, err)

	position := slices.IndexFunc(summaries, func(summary home.IndicatorSummary) bool {
		return summary.Indicator == indicatormodel.SharedSupplierContacts
	})
	require.GreaterOrEqual(t, position, 0)
	assert.Equal(t, int64(2), summaries[position].Total)
	require.Len(t, fake.aggregates, 1)
	assert.Equal(t, []int32{1, 2}, fake.aggregates[0].GetScope().GetAllowed().GetRegionIds())
}

func TestYearlyIndicatorReads(t *testing.T) {
	t.Parallel()
	fake := filteringFake(map[string]tableRows{indicatorCountsByYearTable: {
		countRow(indicatormodel.AcceleratedPayments, 2025, -1, 1),
		countRow(indicatormodel.ContractSumIncrease, 2023, -1, 2),
		countRow(indicatormodel.ContractSumIncrease, 2025, -1, 3),
		countRow(indicatormodel.SuperDumping, 2020, -1, 4),
	}})
	reads := newTablesClient(t, fake).HomeReads()

	byYear, err := reads.GetIndicatorsByYear(t.Context(), 2021, 2025)
	require.NoError(t, err)
	assert.Equal(t, []home.IndicatorYearData{
		{Indicator: indicatormodel.AcceleratedPayments, Label: indicatorLabel(indicatormodel.AcceleratedPayments),
			Years: []home.YearCount{{Year: 2025, Count: 1}}},
		{Indicator: indicatormodel.ContractSumIncrease, Label: indicatorLabel(indicatormodel.ContractSumIncrease),
			Years: []home.YearCount{{Year: 2023, Count: 2}, {Year: 2025, Count: 3}}},
	}, byYear)
	assert.NotEmpty(t, byYear[0].Label)

	none, err := reads.GetIndicatorsByYear(t.Context(), 2030, 2031)
	require.NoError(t, err)
	assert.Nil(t, none, "PostgreSQL returns nil without rows")

	years, err := reads.GetAvailableYears(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int32{2023, 2025}, years, "the fake does not sort; the request does")
	assert.True(t, fake.queries[len(fake.queries)-1].GetOrderBy()[0].GetDirection() == analyticsv1.SortDirection_SORT_DIRECTION_DESC)

	// No catalog indicator is behind an admin feature, so nothing is read.
	queries := len(fake.queries)
	protected, err := reads.GetProtectedIndicatorsByYear(t.Context(), 2016, 2026, []string{indicatormodel.ContractSumIncrease})
	require.NoError(t, err)
	assert.Equal(t, []home.IndicatorYearData{}, protected)
	assert.Len(t, fake.queries, queries)
}

func TestIndicatorsByRegionFollowsPostgresShape(t *testing.T) {
	t.Parallel()
	tables := map[string]tableRows{
		indicatorCountsByRegionTable: {
			countRow(indicatormodel.ContractSumIncrease, 2025, 1, 7),
			countRow(indicatormodel.RepeatedNeed, 2025, 1, 2),
			countRow(indicatormodel.RepeatedNeed, 2025, 0, 5),
			// A task indicator in a region the table does not name is not
			// listed, as PostgreSQL stores those only for named regions.
			countRow(indicatormodel.SuperDumping, 2025, 21, 9),
		},
		regionalTrendsTable: {trendRow(1, 2025, 100), trendRow(2, 2024, 50)},
	}
	regions := []home.RegionName{{ID: 1, Name: "г.Астана"}, {ID: 2, Name: "г.Алматы"}}
	reads := newTablesClient(t, filteringFake(tables)).HomeReads()

	result, err := reads.GetIndicatorsByRegion(t.Context(), 2025, regions)
	require.NoError(t, err)
	require.Len(t, result, 3)

	assert.Equal(t, int32(0), result[0].RegionID)
	assert.Equal(t, unknownRegionName, result[0].RegionName)
	assert.Zero(t, result[0].TotalContracts)
	assert.Equal(t, []home.IndicatorCount{
		{Indicator: indicatormodel.RepeatedNeed, Label: indicatorLabel(indicatormodel.RepeatedNeed), Count: 5},
	}, result[0].Indicators)

	astana := result[1]
	assert.Equal(t, "г.Астана", astana.RegionName)
	assert.Equal(t, int64(100), astana.TotalContracts)
	assert.Equal(t, int64(50), astana.Contracts10MCount)
	assert.Equal(t, int64(3), astana.UniquePairsCount)
	var tasks int
	for _, definition := range home.IndicatorCatalog() {
		if definition.Task {
			tasks++
		}
	}
	require.Len(t, astana.Indicators, tasks+1, "every task indicator and the roadmap signal present")
	assert.True(t, slices.IsSortedFunc(astana.Indicators, func(a, b home.IndicatorCount) int {
		return strings.Compare(a.Indicator, b.Indicator)
	}), "identifier order")
	counts := make(map[string]int64)
	for _, indicator := range astana.Indicators {
		counts[indicator.Indicator] = indicator.Count
	}
	assert.Equal(t, int64(7), counts[indicatormodel.ContractSumIncrease])
	assert.Equal(t, int64(2), counts[indicatormodel.RepeatedNeed])
	assert.Contains(t, counts, indicatormodel.SuperDumping, "zero-filled")

	assert.Zero(t, result[2].TotalContracts, "no trend in 2025")

	outside, err := reads.GetIndicatorsByRegion(t.Context(), 2010, regions)
	require.NoError(t, err)
	require.Len(t, outside, 2, "every region of the table, without region 0")
	catalog := home.IndicatorCatalog()
	require.Len(t, outside[0].Indicators, len(catalog))
	for position, indicator := range outside[0].Indicators {
		assert.Equal(t, catalog[position].Indicator, indicator.Indicator, "catalog order")
		assert.Zero(t, indicator.Count)
	}
}

func TestHighRiskCobiddersCountsGroupsPerYear(t *testing.T) {
	t.Parallel()
	group := func(year int64, share float64) map[string]*analyticsv1.Cell {
		return map[string]*analyticsv1.Cell{"year": integerCell(year), "max_percentage": numberCell(share)}
	}
	tables := map[string]tableRows{
		jointBiddersPairsTable:   {group(2024, 80), group(2024, 70), group(2025, 69.9), group(2025, 95), group(2026, 99)},
		jointBiddersTriplesTable: {group(2025, 50)},
	}
	distinctYears := func(request *analyticsv1.QueryRequest) tableRows {
		rows := matching(tables[request.GetTable()], request.GetWhere())
		if !request.GetDistinct() {
			return rows
		}
		var years tableRows
		for _, row := range rows {
			if !slices.ContainsFunc(years, func(seen map[string]*analyticsv1.Cell) bool {
				return seen["year"].GetInteger() == row["year"].GetInteger()
			}) {
				years = append(years, map[string]*analyticsv1.Cell{"year": row["year"]})
			}
		}
		return years
	}
	tests := []struct {
		name             string
		threshold        float64
		participantCount int32
		want             []home.HighRiskCobiddersYearStats
	}{
		{name: "pairs at the default threshold", participantCount: 2,
			want: []home.HighRiskCobiddersYearStats{{Year: 2024, PairCount: 2}, {Year: 2025, PairCount: 1}}},
		{name: "pairs at a set threshold", threshold: 90, participantCount: 0,
			want: []home.HighRiskCobiddersYearStats{{Year: 2025, PairCount: 1}}},
		{name: "triples", threshold: 40, participantCount: 3,
			want: []home.HighRiskCobiddersYearStats{{Year: 2025, PairCount: 1}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			fake := &tablesFake{answer: distinctYears}
			result, err := newTablesClient(t, fake).HomeReads().GetHighRiskCobiddersByYear(
				t.Context(), 2016, 2025, test.threshold, test.participantCount)
			require.NoError(t, err)
			assert.Equal(t, test.want, result)
			for _, query := range fake.queries {
				assert.True(t, query.GetScope().GetAllRegions(), "every region counts")
			}
		})
	}

	_, err := newTablesClient(t, &tablesFake{}).HomeReads().GetHighRiskCobiddersByYear(t.Context(), 2016, 2025, 70, 4)
	require.ErrorIs(t, err, ErrQuadruplesNotServed)
}

func TestIndicatorsByYearAndRegion(t *testing.T) {
	t.Parallel()
	fake := filteringFake(map[string]tableRows{
		indicatorCountsByRegionTable: {
			countRow(indicatormodel.SharedSupplierContacts, 2025, 5, 1),
			countRow(indicatormodel.ContractSumIncrease, 2024, 5, 2),
			countRow(indicatormodel.ContractSumIncrease, 2025, 5, 3),
			countRow(indicatormodel.ContractSumIncrease, 2025, 6, 4),
		},
		regionalTrendsTable: {trendRow(5, 2024, 10), trendRow(5, 2025, 20), trendRow(6, 2025, 30)},
	})
	result, err := newTablesClient(t, fake).HomeReads().GetIndicatorsByYearAndRegion(t.Context(), 5, 2016, 2025)
	require.NoError(t, err)

	assert.Equal(t, region.NameByID(5), result.RegionName)
	assert.Equal(t, []home.IndicatorYearData{
		{Indicator: indicatormodel.ContractSumIncrease, Label: indicatorLabel(indicatormodel.ContractSumIncrease),
			Years: []home.YearCount{{Year: 2024, Count: 2}, {Year: 2025, Count: 3}}},
		{Indicator: indicatormodel.SharedSupplierContacts, Label: indicatorLabel(indicatormodel.SharedSupplierContacts),
			Years: []home.YearCount{{Year: 2025, Count: 1}}},
	}, result.Indicators, "catalog order")
	assert.Equal(t, []home.YearCount{{Year: 2024, Count: 10}, {Year: 2025, Count: 20}}, result.ContractsByYear)
	assert.Equal(t, []home.YearCount{{Year: 2024, Count: 5}, {Year: 2025, Count: 10}}, result.Contracts10MByYears)

	empty, err := newTablesClient(t, &tablesFake{}).HomeReads().GetIndicatorsByYearAndRegion(t.Context(), 5, 2016, 2025)
	require.NoError(t, err)
	assert.Equal(t, []home.YearCount{}, empty.ContractsByYear, "empty, not nil, as PostgreSQL")
	assert.Equal(t, []home.IndicatorYearData{}, empty.Indicators)
}
