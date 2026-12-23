package analytics

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
)

// The adapter serves every method of the service's repository port except
// Process, which computes the indicator.
var _ interface {
	List(context.Context, anomalousprices.GetParams) ([]anomalousprices.AnomalousPrice, int64, error)
	ListExportBatch(context.Context, anomalousprices.GetParams, int64, int32) ([]anomalousprices.AnomalousPrice, error)
	Comparison(context.Context, int64) (anomalousprices.PriceComparison, error)
	AvailableYears(context.Context) ([]int32, error)
	ListAnomalousPricesYears(context.Context) ([]int, error)
	LastUpdatedAt(context.Context) (*time.Time, error)
} = (*AnomalousPricesReads)(nil)

// anomalousPricesMarketRow is an anomaly priced per piece from its description
// that also has a reference price.
func anomalousPricesMarketRow() map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		"id":                      integerCell(9007199254740991),
		"contract_id":             integerCell(11),
		"contract_plan_id":        integerCell(12),
		"ref_enstru_code":         textCell("262011.000.000001"),
		"ref_enstru_name":         textCell("Ноутбук — 10 шт"),
		"ref_units_code":          textCell("839"),
		"actual_price":            numberCell(5000),
		"extracted_quantity":      integerCell(10),
		"compared_price":          numberCell(500),
		"compared_unit_code":      textCell("796"),
		"compared_to":             textCell("effective compared price from description"),
		"goszakup_median_price":   numberCell(200),
		"goszakup_deviation_pct":  numberCell(150),
		"goszakup_group_size":     integerCell(37),
		"goszakup_lower_quartile": numberCell(100),
		"goszakup_upper_quartile": numberCell(225),
		"goszakup_boundary_price": numberCell(499.99),
		"enstru_median_price":     numberCell(400),
		"enstru_deviation_pct":    numberCell(-25),
		"median_contract_id":      integerCell(21),
		"median_contract_plan_id": integerCell(22),
		"median_customer_bin":     textCell("300"),
		"median_supplier_bin":     textCell("400"),
		"median_ref_enstru_name":  textCell("Ноутбук"),
		"median_contract_price":   numberCell(199.5),
		"customer_bin":            textCell("100"),
		"customer_name":           textCell("Акимат"),
		"supplier_bin":            textCell("200"),
		"supplier_name":           textCell("ТОО"),
		"region_id":               integerCell(4),
		"year":                    integerCell(2025),
		"fakt_trade_name":         textCell("Тендер"),
		"contract_date":           {Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(time.Date(2025, 6, 30, 20, 0, 0, 0, time.UTC))}},
		"trd_buy_id":              integerCell(70),
		"trd_buy_number_anno":     textCell("70-1"),
		"signed_version":          flagCell(true),
		"median_signed_version":   flagCell(false),
	}
}

// anomalousPricesPlainRow is an anomaly compared at its own price, without a
// reference price and without a description.
func anomalousPricesPlainRow() map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		"id":                      integerCell(5),
		"contract_id":             integerCell(31),
		"contract_plan_id":        integerCell(32),
		"ref_enstru_code":         textCell("172312.700.000000"),
		"ref_enstru_name":         textCell(""),
		"ref_units_code":          textCell("796"),
		"actual_price":            numberCell(900),
		"extracted_quantity":      integerCell(0),
		"compared_price":          numberCell(900),
		"compared_unit_code":      textCell("796"),
		"compared_to":             textCell("actual price"),
		"goszakup_median_price":   numberCell(300),
		"goszakup_deviation_pct":  numberCell(200),
		"goszakup_group_size":     integerCell(30),
		"goszakup_lower_quartile": numberCell(300),
		"goszakup_upper_quartile": numberCell(300),
		"goszakup_boundary_price": numberCell(345),
		"median_contract_id":      integerCell(41),
		"median_contract_plan_id": integerCell(42),
		"median_contract_price":   numberCell(300),
		"customer_bin":            textCell("500"),
		"supplier_bin":            textCell("600"),
		"region_id":               integerCell(7),
		"year":                    integerCell(2024),
	}
}

func anomalousPricesFake(rows ...map[string]*analyticsv1.Cell) *tablesFake {
	return &tablesFake{
		tables: map[string]tableRows{
			anomalousPricesTable: rows,
			// The contract of the comparable purchase, where the scope allows it.
			contractsTable: {{"id": integerCell(21), "supplier_bin": textCell("400")}},
		},
		publishedAt: timestamppb.Now(),
	}
}

func TestAnomalousPricesListSendsFilterScopeSortAndPage(t *testing.T) {
	t.Parallel()
	fake := anomalousPricesFake(anomalousPricesMarketRow())
	reads := newTablesClient(t, fake).AnomalousPricesReads()

	_, _, err := reads.List(t.Context(), export.AnomalousPriceCriteria{
		Page: 3, Limit: 50,
		Years:          []int32{2024, 2025},
		Year:           new(2020), // ignored when Years is set
		Months:         []int32{7, 12},
		TradeMethods:   []string{"Тендер", "Аукцион"},
		CustomerSearch: " акимат ",
		CustomerBIN:    "100",
		SupplierSearch: "тоо",
		SupplierBIN:    "200",
		IDSearch:       " 9007199254740991 ",
		ContractID:     "11",
		DeviationType:  new(1),
		SortField:      new("GOSZAKUP_MEDIAN_PRICE"),
		SortOrder:      new("ASC"),
		TruCode:        new("2620"),
		Regions:        []int{4, 7},
		MinDeviation:   new(20.5),
		MaxDeviation:   new(900.0),
	})
	require.NoError(t, err)

	require.Len(t, fake.queries, 1, "the page and its total come from one query")
	request := fake.queries[0]
	assert.Equal(t, "anomalous_prices", request.GetTable())
	assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())
	assert.False(t, request.GetScope().GetAllRegions())
	assert.True(t, request.GetWithTotal())
	assert.Equal(t, uint32(50), request.GetPage().GetLimit())
	assert.Equal(t, uint64(100), request.GetPage().GetOffset())
	assert.Empty(t, request.GetColumns(), "every column is read")
	require.Len(t, request.GetOrderBy(), 1)
	assert.Equal(t, "goszakup_median_price", request.GetOrderBy()[0].GetColumn())
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_ASC, request.GetOrderBy()[0].GetDirection())

	where := request.GetWhere()
	require.Len(t, where, 12)
	for _, candidate := range where {
		for _, condition := range candidate.GetAnyOf() {
			assert.NotEqual(t, "region_id", condition.GetColumn(), "regions travel in the scope only")
		}
	}

	year := clause(t, where, "year").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, year.GetOp())
	require.Len(t, year.GetValues(), 2)
	assert.Equal(t, int64(2024), year.GetValues()[0].GetInteger())
	assert.Equal(t, int64(2025), year.GetValues()[1].GetInteger())

	month := clause(t, where, "contract_date").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_MONTH_IN, month.GetOp())
	assert.Equal(t, int64(7), month.GetValues()[0].GetInteger())
	assert.Equal(t, int64(12), month.GetValues()[1].GetInteger())

	method := clause(t, where, "fakt_trade_name").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, method.GetOp())
	assert.Equal(t, "Тендер", method.GetValues()[0].GetText())
	assert.Equal(t, "Аукцион", method.GetValues()[1].GetText())

	customer := clause(t, where, "customer_name").GetAnyOf()
	require.Len(t, customer, 2, "customer search matches the BIN or the name")
	assert.Equal(t, "customer_bin", customer[0].GetColumn())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_CONTAINS, customer[0].GetOp())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_CONTAINS, customer[1].GetOp())
	assert.Equal(t, "акимат", customer[0].GetValues()[0].GetText(), "search text is trimmed")
	assert.Equal(t, "акимат", customer[1].GetValues()[0].GetText())
	supplier := clause(t, where, "supplier_name").GetAnyOf()
	require.Len(t, supplier, 2, "supplier search matches the BIN or the name")
	assert.Equal(t, "supplier_bin", supplier[0].GetColumn())
	assert.Equal(t, "тоо", supplier[1].GetValues()[0].GetText())

	customerBIN := clausesOn(where, "customer_bin")
	require.Len(t, customerBIN, 2, "the customer search and the BIN filter are separate clauses")
	require.Len(t, customerBIN[1].GetAnyOf(), 1)
	assert.Equal(t, analyticsv1.Operator_OPERATOR_CONTAINS, customerBIN[1].GetAnyOf()[0].GetOp())
	assert.Equal(t, "100", customerBIN[1].GetAnyOf()[0].GetValues()[0].GetText())
	supplierBIN := clausesOn(where, "supplier_bin")
	require.Len(t, supplierBIN, 2)
	require.Len(t, supplierBIN[1].GetAnyOf(), 1)
	assert.Equal(t, "200", supplierBIN[1].GetAnyOf()[0].GetValues()[0].GetText())

	id := clause(t, where, "id").GetAnyOf()
	require.Len(t, id, 1)
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, id[0].GetOp(), "an anomaly is found by its whole identifier")
	assert.Equal(t, int64(9007199254740991), id[0].GetValues()[0].GetInteger())

	contractID := clause(t, where, "contract_id").GetAnyOf()
	require.Len(t, contractID, 1)
	assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, contractID[0].GetOp())
	assert.Equal(t, "11", contractID[0].GetValues()[0].GetText())

	code := clause(t, where, "ref_enstru_code").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, code.GetOp())
	assert.Equal(t, "2620", code.GetValues()[0].GetText())

	deviation := clausesOn(where, "goszakup_deviation_pct")
	require.Len(t, deviation, 2)
	assert.Equal(t, analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, deviation[0].GetAnyOf()[0].GetOp())
	assert.InDelta(t, 20.5, deviation[0].GetAnyOf()[0].GetValues()[0].GetNumber(), 0)
	assert.Equal(t, analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL, deviation[1].GetAnyOf()[0].GetOp())
	assert.InDelta(t, 900, deviation[1].GetAnyOf()[0].GetValues()[0].GetNumber(), 0)
}

func TestAnomalousPricesListDefaults(t *testing.T) {
	t.Parallel()
	fake := anomalousPricesFake(anomalousPricesMarketRow())
	reads := newTablesClient(t, fake).AnomalousPricesReads()

	// No page, limit, sort, or regions; a single year only in Year; an
	// unspecified deviation type; blank searches.
	_, _, err := reads.List(t.Context(), export.AnomalousPriceCriteria{
		Year: new(2025), DeviationType: new(0), CustomerSearch: "  ", IDSearch: " ", TruCode: new(""),
	})
	require.NoError(t, err)

	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.True(t, request.GetScope().GetAllRegions(), "a filter without regions belongs to a user of every region")
	assert.Equal(t, uint32(1), request.GetPage().GetLimit())
	assert.Zero(t, request.GetPage().GetOffset())
	require.Len(t, request.GetOrderBy(), 1)
	assert.Equal(t, "goszakup_deviation_pct", request.GetOrderBy()[0].GetColumn())
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, request.GetOrderBy()[0].GetDirection())

	require.Len(t, request.GetWhere(), 1)
	year := request.GetWhere()[0].GetAnyOf()[0]
	assert.Equal(t, "year", year.GetColumn())
	require.Len(t, year.GetValues(), 1)
	assert.Equal(t, int64(2025), year.GetValues()[0].GetInteger())
}

func TestAnomalousPricesListPageIsBoundedByTheLargestPage(t *testing.T) {
	t.Parallel()
	fake := anomalousPricesFake(anomalousPricesMarketRow())
	reads := newTablesClient(t, fake).AnomalousPricesReads()

	_, _, err := reads.List(t.Context(), export.AnomalousPriceCriteria{Page: 2, Limit: 5000})
	require.NoError(t, err)

	require.Len(t, fake.queries, 1)
	assert.Equal(t, uint32(1000), fake.queries[0].GetPage().GetLimit())
	assert.Equal(t, uint64(1000), fake.queries[0].GetPage().GetOffset())
}

func TestAnomalousPricesOrder(t *testing.T) {
	t.Parallel()
	asc, desc := analyticsv1.SortDirection_SORT_DIRECTION_ASC, analyticsv1.SortDirection_SORT_DIRECTION_DESC

	for _, test := range []struct {
		field, order *string
		column       string
		direction    analyticsv1.SortDirection
	}{
		{nil, nil, "goszakup_deviation_pct", desc},
		{nil, new("ASC"), "goszakup_deviation_pct", asc},
		{new("DEVIATION_PERCENTAGE"), new("DESC"), "goszakup_deviation_pct", desc},
		{new("ENSTRU_DEVIATION_PERCENTAGE"), new("ASC"), "enstru_deviation_pct", asc},
		{new("GOSZAKUP_DEVIATION_PERCENTAGE"), new("DESC"), "goszakup_deviation_pct", desc},
		{new("ACTUAL_PRICE"), new("ASC"), "actual_price", asc},
		{new("ENSTRU_MEDIAN_PRICE"), new("DESC"), "enstru_median_price", desc},
		{new("GOSZAKUP_MEDIAN_PRICE"), new("ASC"), "goszakup_median_price", asc},
		{new("ID"), new("ASC"), "id", asc},
		// Fields the list never sorted by fall back to the deviation.
		{new("YEAR"), new("ASC"), "goszakup_deviation_pct", asc},
		{new("customer_bin; DROP"), nil, "goszakup_deviation_pct", desc},
		// Only the exact word asks for ascending.
		{new("ID"), new("asc"), "id", desc},
	} {
		got := anomalousPricesOrder(export.AnomalousPriceCriteria{SortField: test.field, SortOrder: test.order})
		assert.Equal(t, test.column, got.GetColumn())
		assert.Equal(t, test.direction, got.GetDirection())
	}
}

// Only high prices are anomalies, so a released client that filters by
// direction gets every anomaly or none.
func TestAnomalousPricesDeviationTypes(t *testing.T) {
	t.Parallel()

	for deviationType, want := range map[int]bool{0: true, 1: true, 2: false, 3: true} {
		clauses, matches := anomalousPricesClauses(export.AnomalousPriceCriteria{DeviationType: &deviationType})
		assert.Equal(t, want, matches, "deviation type %d", deviationType)
		assert.Empty(t, clauses, "deviation type %d", deviationType)
	}
}

func TestAnomalousPricesIdentifierSearchThatIsNotANumberAsksNothing(t *testing.T) {
	t.Parallel()
	fake := anomalousPricesFake(anomalousPricesMarketRow())
	reads := newTablesClient(t, fake).AnomalousPricesReads()
	params := export.AnomalousPriceCriteria{Limit: 10, IDSearch: "12a"}

	prices, total, err := reads.List(t.Context(), params)
	require.NoError(t, err)
	assert.Empty(t, prices)
	assert.Zero(t, total)

	batch, err := reads.ListExportBatch(t.Context(), params, 0, 10)
	require.NoError(t, err)
	assert.Empty(t, batch)
	assert.Empty(t, fake.queries)
}

func TestAnomalousPricesListMapsEveryField(t *testing.T) {
	t.Parallel()
	fake := anomalousPricesFake(
		anomalousPricesMarketRow(),
		anomalousPricesPlainRow(),
		// A row with nothing but its identifier.
		map[string]*analyticsv1.Cell{"id": integerCell(6)},
	)
	reads := newTablesClient(t, fake).AnomalousPricesReads()

	prices, total, err := reads.List(t.Context(), export.AnomalousPriceCriteria{Limit: 10})
	require.NoError(t, err)

	assert.Equal(t, int64(3), total)
	require.Len(t, prices, 3)
	assert.Equal(t, export.AnomalousPrice{
		ID:                    9007199254740991,
		ContractID:            11,
		ContractPlanID:        12,
		RefEnstruCode:         "262011.000.000001",
		RefEnstruName:         new("Ноутбук — 10 шт"),
		RefUnitsCode:          "839",
		ActualPrice:           5000,
		ComparedPrice:         new(500.0),
		ComparedUnitCode:      "796",
		ComparedTo:            new("effective compared price from description"),
		EnstruMedianPrice:     new(400.0),
		EnstruDeviationPct:    new(-25.0),
		GoszakupMedianPrice:   new(200.0),
		GoszakupDeviationPct:  new(150.0),
		GoszakupLowerQuartile: new(100.0),
		GoszakupUpperQuartile: new(225.0),
		GoszakupBoundaryPrice: new(499.99),
		GoszakupGroupSize:     new(int64(37)),
		CustomerBin:           "100",
		SupplierBin:           "200",
		RegionID:              4,
		Year:                  2025,
	}, prices[0])
	assert.Nil(t, prices[0].Customer, "the service fills the companies")
	assert.Nil(t, prices[0].Supplier)

	assert.Equal(t, export.AnomalousPrice{
		ID:               5,
		ContractID:       31,
		ContractPlanID:   32,
		RefEnstruCode:    "172312.700.000000",
		RefEnstruName:    nil, // an empty description is no description
		RefUnitsCode:     "796",
		ActualPrice:      900,
		ComparedPrice:    new(900.0),
		ComparedUnitCode: "796",
		ComparedTo:       new("actual price"),
		// There is no reference price to show.
		EnstruMedianPrice:     nil,
		EnstruDeviationPct:    nil,
		GoszakupMedianPrice:   new(300.0),
		GoszakupDeviationPct:  new(200.0),
		GoszakupLowerQuartile: new(300.0),
		GoszakupUpperQuartile: new(300.0),
		GoszakupBoundaryPrice: new(345.0),
		GoszakupGroupSize:     new(int64(30)),
		CustomerBin:           "500",
		SupplierBin:           "600",
		RegionID:              7,
		Year:                  2024,
	}, prices[1])

	assert.Equal(t, export.AnomalousPrice{ID: 6}, prices[2], "missing values map to zero values and nil")
}

func TestAnomalousPricesExportBatchContinuesAfterTheCursor(t *testing.T) {
	t.Parallel()
	fake := anomalousPricesFake(anomalousPricesMarketRow(), anomalousPricesPlainRow())
	reads := newTablesClient(t, fake).AnomalousPricesReads()

	batch, err := reads.ListExportBatch(t.Context(), export.AnomalousPriceCriteria{
		// The page and the sort of the filter do not apply to a batch.
		Page: 4, Limit: 20, SortField: new("ACTUAL_PRICE"), SortOrder: new("ASC"),
		Years: []int32{2025}, Regions: []int{4},
	}, 8, 500)
	require.NoError(t, err)

	require.Len(t, batch, 2)
	assert.Equal(t, int64(9007199254740991), batch[0].ID)
	assert.Equal(t, int64(5), batch[1].ID)

	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.Equal(t, "anomalous_prices", request.GetTable())
	assert.Equal(t, []int32{4}, request.GetScope().GetAllowed().GetRegionIds())
	assert.False(t, request.GetWithTotal())
	assert.Equal(t, uint32(500), request.GetPage().GetLimit())
	assert.Zero(t, request.GetPage().GetOffset())
	require.Len(t, request.GetOrderBy(), 1, "the table is not stored in identifier order")
	assert.Equal(t, "id", request.GetOrderBy()[0].GetColumn())
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_ASC, request.GetOrderBy()[0].GetDirection())

	where := request.GetWhere()
	require.Len(t, where, 2)
	assert.Equal(t, int64(2025), clause(t, where, "year").GetAnyOf()[0].GetValues()[0].GetInteger())
	cursor := clause(t, where, "id").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_GREATER, cursor.GetOp())
	assert.Equal(t, int64(8), cursor.GetValues()[0].GetInteger())
}

func TestAnomalousPricesExportBatchKeepsTheIdentifierSearchApartFromTheCursor(t *testing.T) {
	t.Parallel()
	fake := anomalousPricesFake(anomalousPricesMarketRow())
	reads := newTablesClient(t, fake).AnomalousPricesReads()

	_, err := reads.ListExportBatch(t.Context(), export.AnomalousPriceCriteria{IDSearch: "5"}, 0, 10)
	require.NoError(t, err)

	require.Len(t, fake.queries, 1)
	onID := clausesOn(fake.queries[0].GetWhere(), "id")
	require.Len(t, onID, 2)
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, onID[0].GetAnyOf()[0].GetOp())
	assert.Equal(t, int64(5), onID[0].GetAnyOf()[0].GetValues()[0].GetInteger())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_GREATER, onID[1].GetAnyOf()[0].GetOp())
	assert.Zero(t, onID[1].GetAnyOf()[0].GetValues()[0].GetInteger())
}

func TestAnomalousPricesExportBatchLargerThanAPageIsReadAsConsecutivePages(t *testing.T) {
	t.Parallel()
	rows := make(tableRows, 2300)
	for i := range rows {
		rows[i] = map[string]*analyticsv1.Cell{"id": integerCell(int64(i + 1))}
	}
	fake := &tablesFake{tables: map[string]tableRows{anomalousPricesTable: rows}}
	reads := newTablesClient(t, fake).AnomalousPricesReads()

	batch, err := reads.ListExportBatch(t.Context(), export.AnomalousPriceCriteria{}, 0, 5000)
	require.NoError(t, err)

	require.Len(t, batch, 2300)
	assert.Equal(t, int64(2300), batch[2299].ID)
	require.Len(t, fake.queries, 3)
	for i, want := range []struct {
		limit  uint32
		offset uint64
	}{{1000, 0}, {1000, 1000}, {1000, 2000}} {
		assert.Equal(t, want.limit, fake.queries[i].GetPage().GetLimit())
		assert.Equal(t, want.offset, fake.queries[i].GetPage().GetOffset())
		assert.Equal(t, "id", fake.queries[i].GetOrderBy()[0].GetColumn())
	}

	none, err := reads.ListExportBatch(t.Context(), export.AnomalousPriceCriteria{}, 0, 0)
	require.NoError(t, err)
	assert.Empty(t, none)
	assert.Len(t, fake.queries, 3, "a batch of no rows is not asked for")
}

func TestAnomalousPricesComparisonDescribesTheGroupAndTheBoundary(t *testing.T) {
	t.Parallel()
	fake := anomalousPricesFake(anomalousPricesMarketRow())
	reads := newTablesClient(t, fake).AnomalousPricesReads()

	comparison, err := reads.Comparison(withRegions(region.Astana, region.Almaty), 9007199254740991)
	require.NoError(t, err)

	require.Len(t, fake.queries, 2)
	request := fake.queries[0]
	assert.Equal(t, "anomalous_prices", request.GetTable())
	assert.False(t, request.GetScope().GetAllRegions())
	assert.Equal(t, []int32{int32(region.Astana), int32(region.Almaty)}, request.GetScope().GetAllowed().GetRegionIds(),
		"the identifier of an anomaly does not open it outside the caller's regions")
	assert.Equal(t, uint32(1), request.GetPage().GetLimit())
	assert.Zero(t, request.GetPage().GetOffset())
	assert.Empty(t, request.GetOrderBy())
	require.Len(t, request.GetWhere(), 1)
	id := request.GetWhere()[0].GetAnyOf()
	require.Len(t, id, 1)
	assert.Equal(t, "id", id[0].GetColumn())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, id[0].GetOp())
	require.Len(t, id[0].GetValues(), 1)
	assert.Equal(t, int64(9007199254740991), id[0].GetValues()[0].GetInteger())

	assert.Equal(t, anomalousprices.PriceComparison{
		Actual: anomalousprices.PriceContract{
			ContractID:       11,
			ContractPlanID:   12,
			CustomerBin:      "100",
			SupplierBin:      "200",
			RefEnstruCode:    "262011.000.000001",
			RefUnitsCode:     "839",
			RefEnstruName:    new("Ноутбук — 10 шт"),
			Price:            5000,
			ComparedPrice:    new(500.0),
			ComparedTo:       new("effective compared price from description"),
			ComparedUnitCode: new("796"),
			Year:             2025,
			SignedVersion:    true,
		},
		// The comparable purchase is in the anomaly's catalogue code, year,
		// and compared unit: a set is compared with pieces.
		Median: &anomalousprices.PriceContract{
			ContractID:       21,
			ContractPlanID:   22,
			CustomerBin:      "300",
			SupplierBin:      "400",
			RefEnstruCode:    "262011.000.000001",
			RefUnitsCode:     "796",
			RefEnstruName:    new("Ноутбук"),
			Price:            199.5,
			ComparedPrice:    new(199.5),
			ComparedTo:       nil,
			ComparedUnitCode: new("796"),
			Year:             2025,
		},
		MedianPrice:         200,
		DeviationPercentage: 150,
		LowerQuartile:       new(100.0),
		UpperQuartile:       new(225.0),
		BoundaryPrice:       new(499.99),
		GroupSize:           new(int64(37)),
		ComparedTo:          new("effective compared price from description"),
	}, comparison)
}

// A group spans the country. Its median is a number of the group, while the
// purchase behind it belongs to somebody's region.
func TestAnomalousPricesComparisonLeavesOutAPurchaseOfAnotherRegion(t *testing.T) {
	t.Parallel()
	fake := anomalousPricesFake(anomalousPricesMarketRow())
	fake.tables[contractsTable] = nil
	reads := newTablesClient(t, fake).AnomalousPricesReads()

	comparison, err := reads.Comparison(withRegions(region.Astana), 1)
	require.NoError(t, err)

	assert.Nil(t, comparison.Median)
	assert.InDelta(t, 200, comparison.MedianPrice, 0)
	require.Len(t, fake.queries, 2)
	contracts := fake.queries[1]
	assert.Equal(t, contractsTable, contracts.GetTable())
	assert.Equal(t, []int32{int32(region.Astana)}, contracts.GetScope().GetAllowed().GetRegionIds())
	assert.Equal(t, []string{"id IN 21"}, roadmapSignalWhere(contracts.GetWhere()))
	assert.Equal(t, "b1", fake.queries[0].GetBuildId())
	assert.Equal(t, "b1", contracts.GetBuildId(), "both reads are of one build")

	comparison, err = reads.Comparison(withRegions(), 1)
	require.NoError(t, err)
	assert.NotNil(t, comparison.Median, "a caller of every region sees the purchase")
}

func TestAnomalousPricesComparisonOfAComparablePurchaseWithMissingValues(t *testing.T) {
	t.Parallel()
	row := anomalousPricesMarketRow()
	// The purchase has no description, and the anomaly no compared unit.
	row["median_ref_enstru_name"] = textCell("")
	delete(row, "compared_unit_code")
	delete(row, "compared_to")
	reads := newTablesClient(t, anomalousPricesFake(row)).AnomalousPricesReads()

	comparison, err := reads.Comparison(withRegions(), 1)
	require.NoError(t, err)

	assert.Nil(t, comparison.ComparedTo)
	assert.Nil(t, comparison.Actual.ComparedTo)
	assert.Nil(t, comparison.Actual.ComparedUnitCode)
	require.NotNil(t, comparison.Median)
	assert.Nil(t, comparison.Median.RefEnstruName)
	assert.Equal(t, "839", comparison.Median.RefUnitsCode, "without a compared unit the item's own unit is compared")
	assert.Equal(t, new("839"), comparison.Median.ComparedUnitCode)

	// A purchase is identified by both of its identifiers.
	row["median_contract_plan_id"] = integerCell(0)
	comparison, err = newTablesClient(t, anomalousPricesFake(row)).AnomalousPricesReads().Comparison(withRegions(), 1)
	require.NoError(t, err)
	assert.Nil(t, comparison.Median)
}

func TestAnomalousPricesComparisonOfAnUnknownAnomalyFails(t *testing.T) {
	t.Parallel()
	reads := newTablesClient(t, anomalousPricesFake()).AnomalousPricesReads()

	_, err := reads.Comparison(withRegions(), 404)
	require.ErrorIs(t, err, indicator.ErrRiskIndicatorNotFound)
	require.ErrorContains(t, err, "anomalous price 404")
}

func TestAnomalousPricesComparisonNeedsTheCallersRegions(t *testing.T) {
	t.Parallel()
	fake := anomalousPricesFake(anomalousPricesMarketRow())

	_, err := newTablesClient(t, fake).AnomalousPricesReads().Comparison(t.Context(), 1)
	require.ErrorContains(t, err, "caller regions not found")
	assert.Empty(t, fake.queries)
}

func TestAnomalousPricesYearsAndLastUpdate(t *testing.T) {
	t.Parallel()
	publishedAt := time.Date(2026, 10, 1, 3, 0, 0, 0, time.UTC)
	fake := &tablesFake{
		tables: map[string]tableRows{anomalousPricesTable: {
			{"year": integerCell(2025)}, {"year": integerCell(2023)},
		}},
		publishedAt: timestamppb.New(publishedAt),
	}
	reads := newTablesClient(t, fake).AnomalousPricesReads()

	available, err := reads.AvailableYears(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int32{2025, 2023}, available)

	years, err := reads.ListAnomalousPricesYears(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int{2025, 2023}, years)

	require.Len(t, fake.queries, 2)
	for _, request := range fake.queries {
		assert.Equal(t, "anomalous_prices", request.GetTable())
		assert.True(t, request.GetScope().GetAllRegions(), "which years exist does not depend on the reader")
		assert.Equal(t, []string{"year"}, request.GetColumns())
		assert.True(t, request.GetDistinct())
		assert.Empty(t, request.GetWhere())
		require.Len(t, request.GetOrderBy(), 1)
		assert.Equal(t, "year", request.GetOrderBy()[0].GetColumn())
		assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, request.GetOrderBy()[0].GetDirection())
		assert.Equal(t, uint32(1000), request.GetPage().GetLimit())
	}

	updatedAt, err := reads.LastUpdatedAt(t.Context())
	require.NoError(t, err)
	require.NotNil(t, updatedAt)
	assert.True(t, publishedAt.Equal(*updatedAt))
}

func TestAnomalousPricesLastUpdateBeforeTheFirstBuildIsUnknown(t *testing.T) {
	t.Parallel()
	reads := newTablesClient(t, &tablesFake{}).AnomalousPricesReads()

	updatedAt, err := reads.LastUpdatedAt(t.Context())
	require.NoError(t, err)
	assert.Nil(t, updatedAt)
}

func TestAnomalousPricesExportReadIsNotCappedAtOnePage(t *testing.T) {
	t.Parallel()
	fullPage := make([]*analyticsv1.Row, maxPageSize)
	for i := range fullPage {
		fullPage[i] = &analyticsv1.Row{Cells: []*analyticsv1.Cell{integerCell(int64(i + 1))}}
	}
	fake := &fakeAnalytics{columns: []string{"id"}, rows: fullPage}
	reads := newTestClient(t, fake).AnomalousPricesReads()

	prices, err := reads.ListForExport(t.Context(), export.AnomalousPriceCriteria{Offset: 1500, Limit: 2500})

	require.NoError(t, err)
	assert.Len(t, prices, 2500)
	require.Len(t, fake.queries, 3)
	for i, want := range []struct {
		limit  uint32
		offset uint64
	}{{1000, 1500}, {1000, 2500}, {500, 3500}} {
		assert.Equal(t, want.limit, fake.queries[i].GetPage().GetLimit())
		assert.Equal(t, want.offset, fake.queries[i].GetPage().GetOffset())
	}
}
