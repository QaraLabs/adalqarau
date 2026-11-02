package analytics

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// roadmapSignalTestID is a stored identifier: a 53-bit hash of a row's key.
const roadmapSignalTestID = int64(9007199254740991)

func roadmapSignalIntegersCell(values ...int64) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Integers{Integers: &analyticsv1.IntegerList{Values: values}}}
}

func roadmapSignalTextsCell(values ...string) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Texts{Texts: &analyticsv1.TextList{Values: values}}}
}

// roadmapSignalWhere renders the clauses of a request, one text per clause,
// with the alternatives of a clause separated by " | ".
func roadmapSignalWhere(clauses []*analyticsv1.Clause) []string {
	rendered := make([]string, 0, len(clauses))
	for _, clause := range clauses {
		alternatives := make([]string, 0, len(clause.GetAnyOf()))
		for _, condition := range clause.GetAnyOf() {
			values := make([]string, 0, len(condition.GetValues()))
			for _, value := range condition.GetValues() {
				switch kind := value.GetKind().(type) {
				case *analyticsv1.Value_Integer:
					values = append(values, fmt.Sprint(kind.Integer))
				case *analyticsv1.Value_Text:
					values = append(values, fmt.Sprintf("%q", kind.Text))
				default:
					values = append(values, fmt.Sprintf("%v", kind))
				}
			}
			operator := strings.TrimPrefix(condition.GetOp().String(), "OPERATOR_")
			alternatives = append(alternatives, condition.GetColumn()+" "+operator+" "+strings.Join(values, ","))
		}
		rendered = append(rendered, strings.Join(alternatives, " | "))
	}
	return rendered
}

// roadmapSignalOrder renders the order of a request.
func roadmapSignalOrder(orders []*analyticsv1.Order) []string {
	rendered := make([]string, 0, len(orders))
	for _, order := range orders {
		rendered = append(rendered, order.GetColumn()+" "+strings.TrimPrefix(order.GetDirection().String(), "SORT_DIRECTION_"))
	}
	return rendered
}

// roadmapSignalFullFilter sets everything the roadmap list can filter by
// except what makes some indicators match nothing.
func roadmapSignalFullFilter() indicatormodel.RiskListFilter {
	return indicatormodel.RiskListFilter{
		Year:           new(int32(1999)), // PostgreSQL filters by Years only.
		Years:          []int32{2024, 2025},
		RegionIDs:      []int32{4, 7},
		CustomerSearch: new("ignored"),
		CustomerBIN:    new("100"),
		SupplierSearch: new("ромашка"),
		ContractID:     new("11"),
		TenderID:       new("70"),
		Months:         []int32{3, 12},
		SortField:      new("AMOUNT"),
		SortAsc:        new(false),
		Offset:         40,
		Limit:          20,
	}
}

func TestRoadmapSignalsListSendsFilterScopeOrderAndPage(t *testing.T) {
	t.Parallel()

	const method = "Из одного источника путем прямого заключения договора"
	tests := []struct {
		indicator string
		adjust    func(*indicatormodel.RiskListFilter)
		table     string
		where     []string
		order     []string
	}{
		{
			indicator: indicatormodel.KeyDirectAwardConcentration,
			adjust: func(filter *indicatormodel.RiskListFilter) {
				filter.TruCode = new("1723")
			},
			table: "direct_award_concentration",
			where: []string{
				"fin_year IN 2024,2025",
				`ref_enstru_prefix STARTS_WITH "1723"`,
				`customer_bin CONTAINS "100" | customer_name CONTAINS "100"`,
				`supplier_bin CONTAINS "ромашка" | supplier_name CONTAINS "ромашка"`,
				"contract_ids HAS_ANY 11",
				`trd_buy_number_annos STARTS_WITH "70" | trd_buy_ids HAS_ANY 70`,
				"contract_months HAS_ANY 3,12",
			},
			order: []string{"direct_amount DESC", "fin_year DESC", "region_id DESC", "id DESC"},
		},
		{
			indicator: indicatormodel.KeyRepeatedNeed,
			adjust: func(filter *indicatormodel.RiskListFilter) {
				filter.TruCode = new("1723")
			},
			table: "repeated_need",
			where: []string{
				"year IN 2024,2025",
				`ref_enstru_code STARTS_WITH "1723"`,
				`customer_bin CONTAINS "100" | customer_name CONTAINS "100"`,
				`supplier_bins CONTAINS "ромашка" | supplier_names CONTAINS "ромашка"`,
				"contract_ids HAS_ANY 11",
				`trd_buy_number_annos STARTS_WITH "70" | trd_buy_ids HAS_ANY 70`,
				"contract_months HAS_ANY 3,12",
			},
			order: []string{"allocated_sum DESC", "year DESC", "region_id DESC", "id DESC"},
		},
		{
			indicator: indicatormodel.KeyMultiSupplierFragmentation,
			adjust: func(filter *indicatormodel.RiskListFilter) {
				filter.TruCode = new("1723")
				filter.TradeMethods = []string{method}
			},
			table: "multi_supplier_fragmentation",
			where: []string{
				"year IN 2024,2025",
				`ref_enstru_code STARTS_WITH "1723"`,
				`customer_bin CONTAINS "100" | customer_name CONTAINS "100"`,
				`supplier_bins CONTAINS "ромашка" | supplier_names CONTAINS "ромашка"`,
				"contract_ids HAS_ANY 11",
				`trd_buy_number_annos STARTS_WITH "70" | trd_buy_ids HAS_ANY 70`,
				`fakt_trade_name IN "` + method + `"`,
				"contract_months HAS_ANY 3,12",
			},
			order: []string{"total_sum DESC", "year DESC", "region_id DESC", "id DESC"},
		},
		{
			indicator: indicatormodel.KeyPaymentWithoutAct,
			adjust: func(filter *indicatormodel.RiskListFilter) {
				filter.TruCode = new("1723")
				filter.TradeMethods = []string{method}
				filter.IDSearch = new("55")
			},
			table: "payment_without_act",
			where: []string{
				"year IN 2024,2025",
				`ref_enstru_code STARTS_WITH "1723"`,
				`customer_bin CONTAINS "100" | customer_name CONTAINS "100"`,
				`supplier_bin CONTAINS "ромашка" | supplier_name CONTAINS "ромашка"`,
				`contract_id STARTS_WITH "55"`,
				"contract_id IN 11",
				`trd_buy_number_anno STARTS_WITH "70" | trd_buy_id IN 70`,
				`fakt_trade_name IN "` + method + `"`,
				"contract_date MONTH_IN 3,12",
			},
			order: []string{"contract_sum DESC", "year DESC", "region_id DESC", "contract_id DESC"},
		},
		{
			indicator: indicatormodel.KeySharedSupplierContacts,
			adjust: func(filter *indicatormodel.RiskListFilter) {
				filter.CustomerBIN, filter.CustomerSearch = nil, nil
				filter.SortField = new("COUNT")
			},
			table: "shared_supplier_contact_dimensions",
			where: []string{
				"year IN 2024,2025",
				`supplier_bins CONTAINS "ромашка" | supplier_names CONTAINS "ромашка"`,
				"contract_ids HAS_ANY 11",
				`trd_buy_number_annos STARTS_WITH "70" | trd_buy_ids HAS_ANY 70`,
				"months HAS_ANY 3,12",
			},
			order: []string{"group_size DESC", "year DESC", "region_id DESC", "id DESC"},
		},
		{
			indicator: indicatormodel.KeyAnomalousPrepayment,
			adjust: func(filter *indicatormodel.RiskListFilter) {
				filter.TruCode = new("1723")
				filter.TradeMethods = []string{method}
				filter.IDSearch = new("55")
			},
			table: "anomalous_prepayment",
			where: []string{
				"year IN 2024,2025",
				`ref_enstru_code STARTS_WITH "1723"`,
				`customer_bin CONTAINS "100" | customer_name CONTAINS "100"`,
				`supplier_bin CONTAINS "ромашка" | supplier_name CONTAINS "ромашка"`,
				`id STARTS_WITH "55"`,
				"contract_id IN 11",
				`trd_buy_number_anno STARTS_WITH "70" | trd_buy_id IN 70`,
				`fakt_trade_name IN "` + method + `"`,
				"contract_date MONTH_IN 3,12",
			},
			order: []string{"plan_amount DESC", "year DESC", "region_id DESC", "id DESC"},
		},
	}
	for _, test := range tests {
		t.Run(test.indicator, func(t *testing.T) {
			t.Parallel()
			fake := &tablesFake{tables: map[string]tableRows{test.table: {{}, {}, {}}}}
			reads := newTablesClient(t, fake).RoadmapSignalReads()

			filter := roadmapSignalFullFilter()
			test.adjust(&filter)
			signals, total, err := reads.ListRoadmapSignals(t.Context(), test.indicator, filter)
			require.NoError(t, err)
			assert.Empty(t, signals, "the page starts after the fake's rows")
			assert.Equal(t, int64(3), total)

			require.Len(t, fake.queries, 1, "the page and the total are one query")
			request := fake.queries[0]
			assert.Equal(t, test.table, request.GetTable())
			assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())
			assert.Equal(t, test.where, roadmapSignalWhere(request.GetWhere()))
			assert.Equal(t, test.order, roadmapSignalOrder(request.GetOrderBy()))
			assert.Equal(t, uint32(20), request.GetPage().GetLimit())
			assert.Equal(t, uint64(40), request.GetPage().GetOffset())
			assert.True(t, request.GetWithTotal())
			assert.Empty(t, request.GetColumns())
			assert.False(t, request.GetDistinct())
		})
	}
}

func TestRoadmapSignalsListWithoutFilterReadsEveryRegionNewestFirst(t *testing.T) {
	t.Parallel()

	for indicator, source := range roadmapSignalSources {
		t.Run(indicator, func(t *testing.T) {
			t.Parallel()
			fake := &tablesFake{}
			reads := newTablesClient(t, fake).RoadmapSignalReads()

			_, _, err := reads.ListRoadmapSignals(t.Context(), indicator, indicatormodel.RiskListFilter{Limit: 20})
			require.NoError(t, err)

			require.Len(t, fake.queries, 1)
			request := fake.queries[0]
			assert.Equal(t, source.table, request.GetTable())
			assert.True(t, request.GetScope().GetAllRegions(), "no regions means the user may read all of them")
			assert.Empty(t, request.GetWhere())
			assert.Equal(t, []string{source.year + " DESC", "region_id DESC", source.id + " DESC"}, roadmapSignalOrder(request.GetOrderBy()))
		})
	}
}

func TestRoadmapSignalsSort(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		indicator string
		field     *string
		ascending *bool
		want      []string
	}{
		{
			name: "identifier", indicator: indicatormodel.KeyRepeatedNeed,
			field: new("ID"), ascending: new(true),
			want: []string{"id ASC", "year DESC", "region_id DESC"},
		},
		{
			name: "identifier of a payment is its contract's", indicator: indicatormodel.KeyPaymentWithoutAct,
			field: new("ID"), ascending: new(false),
			want: []string{"contract_id DESC", "year DESC", "region_id DESC"},
		},
		{
			name: "identifier of a planned item", indicator: indicatormodel.KeyAnomalousPrepayment,
			field: new("ID"), ascending: new(true),
			want: []string{"id ASC", "year DESC", "region_id DESC"},
		},
		{
			name: "year replaces the default year order", indicator: indicatormodel.KeyDirectAwardConcentration,
			field: new("YEAR"), ascending: new(true),
			want: []string{"fin_year ASC", "region_id DESC", "id DESC"},
		},
		{
			name: "region replaces the default region order", indicator: indicatormodel.KeySharedSupplierContacts,
			field: new("REGION"), ascending: new(true),
			want: []string{"region_id ASC", "year DESC", "id DESC"},
		},
		{
			name: "share", indicator: indicatormodel.KeyDirectAwardConcentration,
			field: new("SHARE"), ascending: new(false),
			want: []string{"supplier_share DESC", "fin_year DESC", "region_id DESC", "id DESC"},
		},
		{
			name: "share of a payment", indicator: indicatormodel.KeyPaymentWithoutAct,
			field: new("SHARE"), ascending: new(true),
			want: []string{"paid_share ASC", "year DESC", "region_id DESC", "contract_id DESC"},
		},
		{
			name: "share of a prepayment", indicator: indicatormodel.KeyAnomalousPrepayment,
			field: new("SHARE"), ascending: new(true),
			want: []string{"prepayment_percentage ASC", "year DESC", "region_id DESC", "id DESC"},
		},
		{
			name: "count", indicator: indicatormodel.KeyDirectAwardConcentration,
			field: new("COUNT"), ascending: new(true),
			want: []string{"direct_contract_count ASC", "fin_year DESC", "region_id DESC", "id DESC"},
		},
		{
			name: "count of repeated contracts", indicator: indicatormodel.KeyRepeatedNeed,
			field: new("COUNT"), ascending: new(false),
			want: []string{"contract_count DESC", "year DESC", "region_id DESC", "id DESC"},
		},
		{
			name: "count of fragments", indicator: indicatormodel.KeyMultiSupplierFragmentation,
			field: new("COUNT"), ascending: new(false),
			want: []string{"contract_count DESC", "year DESC", "region_id DESC", "id DESC"},
		},
		{
			name: "count of a coverage cell", indicator: indicatormodel.KeyPaymentWithoutAct,
			field: new("COUNT"), ascending: new(false),
			want: []string{"coverage_contract_count DESC", "year DESC", "region_id DESC", "contract_id DESC"},
		},
		{
			name: "count of a prepayment group", indicator: indicatormodel.KeyAnomalousPrepayment,
			field: new("COUNT"), ascending: new(false),
			want: []string{"group_size DESC", "year DESC", "region_id DESC", "id DESC"},
		},
		{
			name: "a value the indicator does not have", indicator: indicatormodel.KeyRepeatedNeed,
			field: new("SHARE"), ascending: new(true),
			want: []string{"year DESC", "region_id DESC", "id DESC"},
		},
		{
			name: "an amount of a signal without money", indicator: indicatormodel.KeySharedSupplierContacts,
			field: new("AMOUNT"), ascending: new(true),
			want: []string{"year DESC", "region_id DESC", "id DESC"},
		},
		{
			name: "an unknown field", indicator: indicatormodel.KeyMultiSupplierFragmentation,
			field: new("customer_bin"), ascending: new(true),
			want: []string{"year DESC", "region_id DESC", "id DESC"},
		},
		{
			name: "a field without a direction", indicator: indicatormodel.KeyMultiSupplierFragmentation,
			field: new("AMOUNT"),
			want:  []string{"year DESC", "region_id DESC", "id DESC"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			source := roadmapSignalSources[test.indicator]
			orders := source.order(indicatormodel.RiskListFilter{SortField: test.field, SortAsc: test.ascending})
			assert.Equal(t, test.want, roadmapSignalOrder(orders))
		})
	}
}

func TestRoadmapSignalsSharedContactsMatchMethodAndMonthOfOneContract(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		methods []string
		months  []int32
		want    []string
	}{
		{name: "methods", methods: []string{"Тендер", "Аукцион"}, want: []string{`trade_methods HAS_ANY "Тендер","Аукцион"`}},
		{name: "months", months: []int32{3}, want: []string{"months HAS_ANY 3"}},
		{
			name: "both", methods: []string{"Тендер", "Аукцион"}, months: []int32{3, 12},
			want: []string{`method_months HAS_ANY "3|Тендер","3|Аукцион","12|Тендер","12|Аукцион"`},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			source := roadmapSignalSources[indicatormodel.KeySharedSupplierContacts]
			clauses, matchable := source.clauses(indicatormodel.RiskListFilter{TradeMethods: test.methods, Months: test.months})
			require.True(t, matchable)
			assert.Equal(t, test.want, roadmapSignalWhere(clauses))
		})
	}
}

func TestRoadmapSignalsSearchByIdentifierAndFreeText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		indicator string
		filter    indicatormodel.RiskListFilter
		want      []string
	}{
		{
			name: "a concentration is found by a prefix of its identifier", indicator: indicatormodel.KeyDirectAwardConcentration,
			filter: indicatormodel.RiskListFilter{IDSearch: new("900")},
			want:   []string{`id STARTS_WITH "900"`},
		},
		{
			name: "a repeated need is found by a prefix of its identifier", indicator: indicatormodel.KeyRepeatedNeed,
			filter: indicatormodel.RiskListFilter{IDSearch: new("900")},
			want:   []string{`id STARTS_WITH "900"`},
		},
		{
			name: "a fragmentation is found by a prefix of its identifier", indicator: indicatormodel.KeyMultiSupplierFragmentation,
			filter: indicatormodel.RiskListFilter{IDSearch: new("900")},
			want:   []string{`id STARTS_WITH "900"`},
		},
		{
			name: "a shared contact, through its signal's identifier, is found by a prefix of its identifier", indicator: indicatormodel.KeySharedSupplierContacts,
			filter: indicatormodel.RiskListFilter{IDSearch: new("900")},
			want:   []string{`id STARTS_WITH "900"`},
		},
		{
			name: "text that is not a number is sent as it is and matches no identifier", indicator: indicatormodel.KeyRepeatedNeed,
			filter: indicatormodel.RiskListFilter{IDSearch: new("abc")},
			want:   []string{`id STARTS_WITH "abc"`},
		},
		{
			name: "free text is used without a BIN", indicator: indicatormodel.KeyRepeatedNeed,
			filter: indicatormodel.RiskListFilter{CustomerSearch: new("акимат"), SupplierBIN: new("200"), SupplierSearch: new("ignored")},
			want: []string{
				`customer_bin CONTAINS "акимат" | customer_name CONTAINS "акимат"`,
				`supplier_bins CONTAINS "200" | supplier_names CONTAINS "200"`,
			},
		},
		{
			name: "a tender number that is not an identifier", indicator: indicatormodel.KeyMultiSupplierFragmentation,
			filter: indicatormodel.RiskListFilter{TenderID: new("70-1")},
			want:   []string{`trd_buy_number_annos STARTS_WITH "70-1"`},
		},
		{
			name: "empty texts are no filter", indicator: indicatormodel.KeyPaymentWithoutAct,
			filter: indicatormodel.RiskListFilter{
				TruCode: new(""), CustomerBIN: new(""), SupplierSearch: new(""),
				IDSearch: new(""), ContractID: new(""), TenderID: new(""),
			},
			want: []string{},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			clauses, matchable := roadmapSignalSources[test.indicator].clauses(test.filter)
			require.True(t, matchable)
			assert.Equal(t, test.want, roadmapSignalWhere(clauses))
		})
	}
}

func TestRoadmapSignalsFilterThatMatchesNothingIsNotRead(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		indicator string
		filter    indicatormodel.RiskListFilter
	}{
		{
			name: "direct awards record no method to filter by", indicator: indicatormodel.KeyDirectAwardConcentration,
			filter: indicatormodel.RiskListFilter{TradeMethods: []string{"Тендер"}},
		},
		{
			name: "repeated needs record no method", indicator: indicatormodel.KeyRepeatedNeed,
			filter: indicatormodel.RiskListFilter{TradeMethods: []string{"Тендер"}},
		},
		{
			name: "shared contacts have no subject code", indicator: indicatormodel.KeySharedSupplierContacts,
			filter: indicatormodel.RiskListFilter{TruCode: new("1723")},
		},
		{
			name: "shared contacts have no customer", indicator: indicatormodel.KeySharedSupplierContacts,
			filter: indicatormodel.RiskListFilter{CustomerSearch: new("акимат")},
		},
		{
			name: "shared contacts have no customer BIN", indicator: indicatormodel.KeySharedSupplierContacts,
			filter: indicatormodel.RiskListFilter{CustomerBIN: new("100")},
		},
		{
			name: "a contract is matched by its exact identifier", indicator: indicatormodel.KeyMultiSupplierFragmentation,
			filter: indicatormodel.RiskListFilter{ContractID: new("11a")},
		},
		{
			name: "a contract identifier is compared as text", indicator: indicatormodel.KeyAnomalousPrepayment,
			filter: indicatormodel.RiskListFilter{ContractID: new("011")},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			fake := &tablesFake{}
			reads := newTablesClient(t, fake).RoadmapSignalReads()
			test.filter.Limit = 20

			signals, total, err := reads.ListRoadmapSignals(t.Context(), test.indicator, test.filter)
			require.NoError(t, err)
			assert.NotNil(t, signals)
			assert.Empty(t, signals)
			assert.Zero(t, total)

			rows, err := reads.ListRoadmapExport(t.Context(), test.indicator, test.filter)
			require.NoError(t, err)
			assert.NotNil(t, rows)
			assert.Empty(t, rows)

			assert.Empty(t, fake.queries)
		})
	}
}

func TestRoadmapSignalsMapDirectAwardConcentration(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{"direct_award_concentration": {
		{
			"id":                      integerCell(roadmapSignalTestID),
			"customer_bin":            textCell("100"),
			"customer_name":           textCell("Акимат"),
			"supplier_bin":            textCell("200"),
			"supplier_name":           textCell("Ромашка"),
			"ref_enstru_prefix":       textCell("1723"),
			"fin_year":                integerCell(2025),
			"region_id":               integerCell(0),
			"region_ids":              roadmapSignalIntegersCell(4, 7),
			"direct_amount":           numberCell(700.5),
			"category_direct_amount":  numberCell(900),
			"category_total_amount":   numberCell(1000),
			"supplier_share":          numberCell(0.78),
			"strict_direct_share":     numberCell(0.9),
			"supplier_contract_count": integerCell(3),
			"direct_contract_count":   integerCell(5),
			"supplier_count":          integerCell(2),
			"contract_ids":            roadmapSignalIntegersCell(11, 12, 13),
			"methods":                 roadmapSignalTextsCell("Из одного источника"),
			"contract_months":         roadmapSignalIntegersCell(3),
			"trd_buy_ids":             roadmapSignalIntegersCell(70),
			"trd_buy_number_annos":    roadmapSignalTextsCell("70-1"),
		},
		{},
	}}}
	reads := newTablesClient(t, fake).RoadmapSignalReads()

	signals, total, err := reads.ListRoadmapSignals(t.Context(),
		indicatormodel.KeyDirectAwardConcentration, indicatormodel.RiskListFilter{Limit: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)

	require.Len(t, signals, 2)
	assert.Equal(t, indicatormodel.RoadmapSignal{
		Indicator:       "direct_award_concentration",
		ID:              roadmapSignalTestID,
		Customer:        &indicatormodel.CompanyIdentity{BIN: "100", Name: "Акимат"},
		Suppliers:       []indicatormodel.CompanyIdentity{{BIN: "200", Name: "Ромашка"}},
		Year:            2025,
		RegionID:        0,
		ContractIDs:     []int64{11, 12, 13},
		ContractPlanIDs: []int64{},
		RefEnstruCode:   "1723",
		AmountMetrics:   map[string]float64{"direct_amount": 700.5, "category_direct_amount": 900, "category_total_amount": 1000},
		ShareMetrics:    map[string]float64{"supplier_share": 0.78, "strict_direct_share": 0.9},
		CountMetrics:    map[string]int64{"supplier_contract_count": 3, "direct_contract_count": 5, "supplier_count": 2},
	}, signals[0])
	assert.Equal(t, indicatormodel.RoadmapSignal{
		Indicator:       "direct_award_concentration",
		Suppliers:       []indicatormodel.CompanyIdentity{},
		ContractIDs:     []int64{},
		ContractPlanIDs: []int64{},
		AmountMetrics:   map[string]float64{"direct_amount": 0, "category_direct_amount": 0, "category_total_amount": 0},
		ShareMetrics:    map[string]float64{"supplier_share": 0, "strict_direct_share": 0},
		CountMetrics:    map[string]int64{"supplier_contract_count": 0, "direct_contract_count": 0, "supplier_count": 0},
	}, signals[1], "a row of missing values")
}

func TestRoadmapSignalsMapRepeatedNeed(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{"repeated_need": {
		{
			"id":                     integerCell(roadmapSignalTestID),
			"customer_bin":           textCell("100"),
			"customer_name":          textCell("Акимат"),
			"ref_enstru_code":        textCell("172311.500.000001"),
			"ref_units_code":         textCell("796"),
			"normalized_description": textCell("бумага офисная"),
			"quantity":               numberCell(10),
			"allocated_sum":          numberCell(900.5),
			"year":                   integerCell(2025),
			"region_id":              integerCell(4),
			"anchor_contract_id":     integerCell(13),
			"anchor_contract_date":   {Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC))}},
			"contract_count":         integerCell(3),
			"supplier_count":         integerCell(2),
			// The anchor first, and its supplier first.
			"contract_ids":         roadmapSignalIntegersCell(13, 11, 12),
			"supplier_bins":        roadmapSignalTextsCell("300", "200"),
			"supplier_names":       roadmapSignalTextsCell("Лютик", "Ромашка"),
			"contract_months":      roadmapSignalIntegersCell(1, 3),
			"trd_buy_ids":          roadmapSignalIntegersCell(70),
			"trd_buy_number_annos": roadmapSignalTextsCell("70-1"),
		},
		{},
	}}}
	reads := newTablesClient(t, fake).RoadmapSignalReads()

	signals, _, err := reads.ListRoadmapSignals(t.Context(), indicatormodel.KeyRepeatedNeed, indicatormodel.RiskListFilter{Limit: 20})
	require.NoError(t, err)

	require.Len(t, signals, 2)
	assert.Equal(t, indicatormodel.RoadmapSignal{
		Indicator: "repeated_need",
		ID:        roadmapSignalTestID,
		Customer:  &indicatormodel.CompanyIdentity{BIN: "100", Name: "Акимат"},
		// Suppliers are in BIN order, each with its own name.
		Suppliers:       []indicatormodel.CompanyIdentity{{BIN: "200", Name: "Ромашка"}, {BIN: "300", Name: "Лютик"}},
		Year:            2025,
		RegionID:        4,
		ContractIDs:     []int64{13, 11, 12},
		ContractPlanIDs: []int64{},
		RefEnstruCode:   "172311.500.000001",
		RefEnstruName:   "бумага офисная",
		RefUnitsCode:    "796",
		AmountMetrics:   map[string]float64{"allocated_sum": 900.5},
		ShareMetrics:    map[string]float64{},
		CountMetrics:    map[string]int64{"contract_count": 3, "supplier_count": 2},
	}, signals[0])
	assert.Equal(t, indicatormodel.RoadmapSignal{
		Indicator:       "repeated_need",
		Suppliers:       []indicatormodel.CompanyIdentity{},
		ContractIDs:     []int64{},
		ContractPlanIDs: []int64{},
		AmountMetrics:   map[string]float64{"allocated_sum": 0},
		ShareMetrics:    map[string]float64{},
		CountMetrics:    map[string]int64{"contract_count": 0, "supplier_count": 0},
	}, signals[1], "a row of missing values")
}

func TestRoadmapSignalsMapMultiSupplierFragmentation(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{"multi_supplier_fragmentation": {
		{
			"id":                     integerCell(roadmapSignalTestID),
			"customer_bin":           textCell("100"),
			"customer_name":          textCell("Акимат"),
			"ref_enstru_code":        textCell("172311.500.000001"),
			"ref_units_code":         textCell("796"),
			"ref_enstru_name":        textCell("Бумага — офисная"),
			"ref_enstru_desc":        textCell("Бумага"),
			"ref_enstru_extra_desc":  textCell("офисная"),
			"normalized_description": textCell("бумага офисная"),
			"fakt_trade_name":        textCell("Из одного источника"),
			"region_id":              integerCell(4),
			"year":                   integerCell(2025),
			"month_start":            integerCell(2),
			"month_end":              integerCell(3),
			"total_sum":              numberCell(900.5),
			"avg_month_sum":          numberCell(300.25),
			"months_count":           integerCell(2),
			"contract_count":         integerCell(3),
			"supplier_count":         integerCell(2),
			"contract_ids":           roadmapSignalIntegersCell(11, 12, 13),
			// A supplier without a stored name keeps its BIN.
			"supplier_bins":        roadmapSignalTextsCell("200", "300"),
			"supplier_names":       roadmapSignalTextsCell("Ромашка"),
			"contract_months":      roadmapSignalIntegersCell(2, 3),
			"trd_buy_ids":          roadmapSignalIntegersCell(70),
			"trd_buy_number_annos": roadmapSignalTextsCell("70-1"),
		},
		{},
	}}}
	reads := newTablesClient(t, fake).RoadmapSignalReads()

	signals, _, err := reads.ListRoadmapSignals(t.Context(),
		indicatormodel.KeyMultiSupplierFragmentation, indicatormodel.RiskListFilter{Limit: 20})
	require.NoError(t, err)

	require.Len(t, signals, 2)
	assert.Equal(t, indicatormodel.RoadmapSignal{
		Indicator:       "multi_supplier_fragmentation",
		ID:              roadmapSignalTestID,
		Customer:        &indicatormodel.CompanyIdentity{BIN: "100", Name: "Акимат"},
		Suppliers:       []indicatormodel.CompanyIdentity{{BIN: "200", Name: "Ромашка"}, {BIN: "300"}},
		Year:            2025,
		RegionID:        4,
		ContractIDs:     []int64{11, 12, 13},
		ContractPlanIDs: []int64{},
		RefEnstruCode:   "172311.500.000001",
		RefEnstruName:   "Бумага — офисная",
		RefUnitsCode:    "796",
		AmountMetrics:   map[string]float64{"total_sum": 900.5, "avg_month_sum": 300.25},
		ShareMetrics:    map[string]float64{},
		CountMetrics:    map[string]int64{"months_count": 2, "contract_count": 3, "supplier_count": 2},
	}, signals[0])
	assert.Equal(t, indicatormodel.RoadmapSignal{
		Indicator:       "multi_supplier_fragmentation",
		Suppliers:       []indicatormodel.CompanyIdentity{},
		ContractIDs:     []int64{},
		ContractPlanIDs: []int64{},
		AmountMetrics:   map[string]float64{"total_sum": 0, "avg_month_sum": 0},
		ShareMetrics:    map[string]float64{},
		CountMetrics:    map[string]int64{"months_count": 0, "contract_count": 0, "supplier_count": 0},
	}, signals[1], "a row of missing values")
}

func TestRoadmapSignalsMapPaymentWithoutAct(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{"payment_without_act": {
		{
			"contract_id":                 integerCell(11),
			"customer_bin":                textCell("100"),
			"customer_name":               textCell("Акимат"),
			"supplier_bin":                textCell("200"),
			"supplier_name":               textCell("Ромашка"),
			"year":                        integerCell(2025),
			"region_id":                   integerCell(4),
			"fakt_trade_name":             textCell("Тендер"),
			"ref_enstru_code":             textCell("172311.500.000001"),
			"ref_enstru_name":             textCell("Бумага"),
			"ref_units_code":              textCell("796"),
			"contract_sum":                numberCell(1000),
			"paid_sum":                    numberCell(900),
			"paid_share":                  numberCell(0.9),
			"first_payment_days":          numberCell(2.5),
			"act_coverage":                numberCell(0.85),
			"coverage_contract_count":     integerCell(40),
			"coverage_act_contract_count": integerCell(34),
			"trd_buy_id":                  integerCell(70),
			"trd_buy_number_anno":         textCell("70-1"),
		},
		// A contract whose planned items name several subjects has none,
		// and a contract can lack a customer or a supplier.
		{"contract_id": integerCell(12)},
	}}}
	reads := newTablesClient(t, fake).RoadmapSignalReads()

	signals, _, err := reads.ListRoadmapSignals(t.Context(), indicatormodel.KeyPaymentWithoutAct, indicatormodel.RiskListFilter{Limit: 20})
	require.NoError(t, err)

	require.Len(t, signals, 2)
	assert.Equal(t, indicatormodel.RoadmapSignal{
		Indicator:       "payment_without_act",
		ID:              11,
		Customer:        &indicatormodel.CompanyIdentity{BIN: "100", Name: "Акимат"},
		Suppliers:       []indicatormodel.CompanyIdentity{{BIN: "200", Name: "Ромашка"}},
		Year:            2025,
		RegionID:        4,
		ContractIDs:     []int64{11},
		ContractPlanIDs: []int64{},
		RefEnstruCode:   "172311.500.000001",
		RefEnstruName:   "Бумага",
		RefUnitsCode:    "796",
		AmountMetrics:   map[string]float64{"contract_sum": 1000, "paid_sum": 900},
		ShareMetrics:    map[string]float64{"paid_share": 0.9, "act_coverage": 0.85},
		CountMetrics:    map[string]int64{"coverage_contract_count": 40, "coverage_act_contract_count": 34},
	}, signals[0])
	assert.Equal(t, indicatormodel.RoadmapSignal{
		Indicator:       "payment_without_act",
		ID:              12,
		Suppliers:       []indicatormodel.CompanyIdentity{},
		ContractIDs:     []int64{12},
		ContractPlanIDs: []int64{},
		AmountMetrics:   map[string]float64{"contract_sum": 0, "paid_sum": 0},
		ShareMetrics:    map[string]float64{"paid_share": 0, "act_coverage": 0},
		CountMetrics:    map[string]int64{"coverage_contract_count": 0, "coverage_act_contract_count": 0},
	}, signals[1], "a row of missing values")
}

func TestRoadmapSignalsMapSharedSupplierContacts(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{"shared_supplier_contact_dimensions": {
		{
			"id":            integerCell(roadmapSignalTestID),
			"supplier_bin":  textCell("300"),
			"supplier_name": textCell("Лютик"),
			"contact_type":  textCell("phone"),
			"group_size":    integerCell(3),
			// The signal's supplier first, then the suppliers linked to it.
			"supplier_bins":        roadmapSignalTextsCell("300", "200", "400"),
			"supplier_names":       roadmapSignalTextsCell("Лютик", "Ромашка", "Василёк"),
			"year":                 integerCell(2025),
			"region_id":            integerCell(4),
			"contract_ids":         roadmapSignalIntegersCell(11, 12),
			"trade_methods":        roadmapSignalTextsCell("Тендер"),
			"months":               roadmapSignalIntegersCell(3),
			"method_months":        roadmapSignalTextsCell("3|Тендер"),
			"trd_buy_ids":          roadmapSignalIntegersCell(70),
			"trd_buy_number_annos": roadmapSignalTextsCell("70-1"),
			// The table has no customer; one is never made up.
			"customer_bin": textCell("100"),
		},
		{},
	}}}
	reads := newTablesClient(t, fake).RoadmapSignalReads()

	signals, _, err := reads.ListRoadmapSignals(t.Context(),
		indicatormodel.KeySharedSupplierContacts, indicatormodel.RiskListFilter{Limit: 20})
	require.NoError(t, err)

	require.Len(t, signals, 2)
	assert.Equal(t, indicatormodel.RoadmapSignal{
		Indicator: "shared_supplier_contacts",
		ID:        roadmapSignalTestID,
		Suppliers: []indicatormodel.CompanyIdentity{
			{BIN: "200", Name: "Ромашка"}, {BIN: "300", Name: "Лютик"}, {BIN: "400", Name: "Василёк"},
		},
		Year:            2025,
		RegionID:        4,
		ContractIDs:     []int64{11, 12},
		ContractPlanIDs: []int64{},
		AmountMetrics:   map[string]float64{},
		ShareMetrics:    map[string]float64{},
		CountMetrics:    map[string]int64{"supplier_count": 3},
	}, signals[0])
	assert.Equal(t, indicatormodel.RoadmapSignal{
		Indicator:       "shared_supplier_contacts",
		Suppliers:       []indicatormodel.CompanyIdentity{},
		ContractIDs:     []int64{},
		ContractPlanIDs: []int64{},
		AmountMetrics:   map[string]float64{},
		ShareMetrics:    map[string]float64{},
		CountMetrics:    map[string]int64{"supplier_count": 0},
	}, signals[1], "a row of missing values")
}

func TestRoadmapSignalsMapAnomalousPrepayment(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{"anomalous_prepayment": {
		{
			"id":                          integerCell(roadmapSignalTestID),
			"contract_id":                 integerCell(11),
			"contract_plan_id":            integerCell(501),
			"customer_bin":                textCell("100"),
			"customer_name":               textCell("Акимат"),
			"supplier_bin":                textCell("200"),
			"supplier_name":               textCell("Ромашка"),
			"year":                        integerCell(2025),
			"region_id":                   integerCell(4),
			"fakt_trade_name":             textCell("Тендер"),
			"ref_enstru_code":             textCell("172311.500.000001"),
			"ref_enstru_name":             textCell("Бумага"),
			"ref_units_code":              textCell("796"),
			"prepayment_percentage":       numberCell(90),
			"plan_amount":                 numberCell(1000.5),
			"group_size":                  integerCell(40),
			"group_max_prepayment":        numberCell(100),
			"group_median_prepayment":     numberCell(30),
			"group_mad_prepayment":        numberCell(10),
			"robust_deviation":            numberCell(4.05),
			"first_payment_within_window": {Kind: &analyticsv1.Cell_Flag{Flag: true}},
			"trd_buy_id":                  integerCell(70),
			"trd_buy_number_anno":         textCell("70-1"),
		},
		{"id": integerCell(77), "contract_id": integerCell(12), "contract_plan_id": integerCell(502)},
	}}}
	reads := newTablesClient(t, fake).RoadmapSignalReads()

	signals, _, err := reads.ListRoadmapSignals(t.Context(), indicatormodel.KeyAnomalousPrepayment, indicatormodel.RiskListFilter{Limit: 20})
	require.NoError(t, err)

	require.Len(t, signals, 2)
	assert.Equal(t, indicatormodel.RoadmapSignal{
		Indicator:       "anomalous_prepayment",
		ID:              roadmapSignalTestID,
		Customer:        &indicatormodel.CompanyIdentity{BIN: "100", Name: "Акимат"},
		Suppliers:       []indicatormodel.CompanyIdentity{{BIN: "200", Name: "Ромашка"}},
		Year:            2025,
		RegionID:        4,
		ContractIDs:     []int64{11},
		ContractPlanIDs: []int64{501},
		RefEnstruCode:   "172311.500.000001",
		RefEnstruName:   "Бумага",
		RefUnitsCode:    "796",
		AmountMetrics:   map[string]float64{"plan_amount": 1000.5},
		ShareMetrics: map[string]float64{
			"prepayment_percentage": 90, "group_max_prepayment": 100, "group_median_prepayment": 30, "robust_deviation": 4.05,
		},
		CountMetrics: map[string]int64{"group_size": 40},
	}, signals[0])
	assert.Equal(t, indicatormodel.RoadmapSignal{
		Indicator:       "anomalous_prepayment",
		ID:              77,
		Suppliers:       []indicatormodel.CompanyIdentity{},
		ContractIDs:     []int64{12},
		ContractPlanIDs: []int64{502},
		AmountMetrics:   map[string]float64{"plan_amount": 0},
		ShareMetrics: map[string]float64{
			"prepayment_percentage": 0, "group_max_prepayment": 0, "group_median_prepayment": 0, "robust_deviation": 0,
		},
		CountMetrics: map[string]int64{"group_size": 0},
	}, signals[1], "a row of missing values")
}

func TestRoadmapSignalsExportReadsWholeBatchAndMapsRows(t *testing.T) {
	t.Parallel()
	rows := make(tableRows, 0, 2500)
	for i := range 2500 {
		rows = append(rows, map[string]*analyticsv1.Cell{
			"id":        integerCell(int64(i + 1)),
			"year":      integerCell(2025),
			"region_id": integerCell(4),
		})
	}
	rows[0] = map[string]*analyticsv1.Cell{
		"id":                     integerCell(roadmapSignalTestID),
		"customer_bin":           textCell("100"),
		"customer_name":          textCell("Акимат"),
		"ref_enstru_code":        textCell("1723"),
		"ref_units_code":         textCell("796"),
		"normalized_description": textCell("бумага"),
		"allocated_sum":          numberCell(900.5),
		"year":                   integerCell(2025),
		"region_id":              integerCell(4),
		"contract_count":         integerCell(2),
		"supplier_count":         integerCell(2),
		"contract_ids":           roadmapSignalIntegersCell(13, 11),
		"supplier_bins":          roadmapSignalTextsCell("300", "200"),
		"supplier_names":         roadmapSignalTextsCell("Лютик", "Ромашка"),
	}
	fake := &tablesFake{tables: map[string]tableRows{"repeated_need": rows}}
	reads := newTablesClient(t, fake).RoadmapSignalReads()

	batch, err := reads.ListRoadmapExport(t.Context(), indicatormodel.KeyRepeatedNeed, indicatormodel.RiskListFilter{
		Years: []int32{2025}, RegionIDs: []int32{4}, Limit: 4000,
	})
	require.NoError(t, err)

	require.Len(t, fake.queries, 3, "a batch larger than an analytics service page is read in pages")
	for position, request := range fake.queries {
		assert.Equal(t, "repeated_need", request.GetTable())
		assert.Equal(t, []int32{4}, request.GetScope().GetAllowed().GetRegionIds())
		assert.Equal(t, []string{"year IN 2025"}, roadmapSignalWhere(request.GetWhere()))
		assert.Equal(t, []string{"year DESC", "region_id DESC", "id DESC"}, roadmapSignalOrder(request.GetOrderBy()))
		assert.Equal(t, uint32(1000), request.GetPage().GetLimit())
		assert.Equal(t, uint64(position*1000), request.GetPage().GetOffset())
		assert.False(t, request.GetWithTotal())
	}

	require.Len(t, batch, 2500)
	first := batch[0]
	assert.Equal(t, roadmapSignalTestID, first.ID)
	assert.Equal(t, fmt.Sprintf("repeated_need:%d", roadmapSignalTestID), first.EvidenceKey)
	assert.Equal(t, "100", first.CustomerBIN)
	assert.Equal(t, "200, 300", first.SupplierBIN)
	assert.Equal(t, int32(2025), first.Year)
	assert.Equal(t, int32(4), first.RegionID)
	assert.Empty(t, first.CalculatedAt)

	// The evidence is the signal itself, as the list returns it.
	var evidence indicatormodel.RoadmapSignal
	require.NoError(t, json.Unmarshal([]byte(first.Evidence), &evidence))
	signals, _, err := reads.ListRoadmapSignals(t.Context(), indicatormodel.KeyRepeatedNeed, indicatormodel.RiskListFilter{Limit: 1})
	require.NoError(t, err)
	require.Len(t, signals, 1)
	assert.Equal(t, signals[0], evidence)
	assert.Contains(t, first.Evidence, `"contract_plan_ids":[]`, "an empty list is a list, as PostgreSQL returns it")
	assert.Contains(t, first.Evidence, `"share_metrics":{}`)

	last := batch[2499]
	assert.Equal(t, int64(2500), last.ID)
	assert.Empty(t, last.CustomerBIN)
	assert.Empty(t, last.SupplierBIN)
}

func TestRoadmapSignalsExportContinuesFromOffset(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{"payment_without_act": {
		{"contract_id": integerCell(11)}, {"contract_id": integerCell(12)}, {"contract_id": integerCell(13)},
	}}}
	reads := newTablesClient(t, fake).RoadmapSignalReads()

	batch, err := reads.ListRoadmapExport(t.Context(), indicatormodel.KeyPaymentWithoutAct, indicatormodel.RiskListFilter{
		Limit: 4000, Offset: 2,
	})
	require.NoError(t, err)

	require.Len(t, fake.queries, 1)
	assert.Equal(t, uint64(2), fake.queries[0].GetPage().GetOffset())
	assert.True(t, fake.queries[0].GetScope().GetAllRegions())
	require.Len(t, batch, 1)
	assert.Equal(t, int64(13), batch[0].ID)
	assert.Equal(t, "payment_without_act:13", batch[0].EvidenceKey)
}

func TestRoadmapSignalsListYears(t *testing.T) {
	t.Parallel()

	for indicator, source := range roadmapSignalSources {
		t.Run(indicator, func(t *testing.T) {
			t.Parallel()
			fake := &tablesFake{tables: map[string]tableRows{source.table: {
				{source.year: integerCell(2025)}, {source.year: integerCell(2024)}, {source.year: integerCell(0)},
			}}}
			reads := newTablesClient(t, fake).RoadmapSignalReads()

			years, err := reads.ListYears(t.Context(), indicator)
			require.NoError(t, err)
			assert.Equal(t, []int32{2025, 2024}, years, "a contract without a financial year has no year to offer")

			require.Len(t, fake.queries, 1)
			request := fake.queries[0]
			assert.Equal(t, source.table, request.GetTable())
			assert.True(t, request.GetScope().GetAllRegions(), "years are read across regions")
			assert.Equal(t, []string{source.year}, request.GetColumns())
			assert.True(t, request.GetDistinct())
			assert.Empty(t, request.GetWhere())
			assert.Equal(t, []string{source.year + " DESC"}, roadmapSignalOrder(request.GetOrderBy()))
			assert.Equal(t, uint32(1000), request.GetPage().GetLimit())
		})
	}
}

func TestRoadmapSignalsYearColumnOfEachTable(t *testing.T) {
	t.Parallel()

	want := map[string][2]string{
		indicatormodel.KeyDirectAwardConcentration:   {"direct_award_concentration", "fin_year"},
		indicatormodel.KeyRepeatedNeed:               {"repeated_need", "year"},
		indicatormodel.KeyMultiSupplierFragmentation: {"multi_supplier_fragmentation", "year"},
		indicatormodel.KeyPaymentWithoutAct:          {"payment_without_act", "year"},
		indicatormodel.KeySharedSupplierContacts:     {"shared_supplier_contact_dimensions", "year"},
		indicatormodel.KeyAnomalousPrepayment:        {"anomalous_prepayment", "year"},
	}
	require.Len(t, roadmapSignalSources, len(want))
	for indicator, expected := range want {
		source := roadmapSignalSources[indicator]
		assert.Equal(t, expected, [2]string{source.table, source.year}, indicator)
	}
}

func TestRoadmapSignalsLastUpdatedIsThePublishTime(t *testing.T) {
	t.Parallel()
	publishedAt := time.Date(2026, 10, 14, 3, 0, 0, 0, time.UTC)

	for indicator := range roadmapSignalSources {
		t.Run(indicator, func(t *testing.T) {
			t.Parallel()
			reads := newTablesClient(t, &tablesFake{publishedAt: timestamppb.New(publishedAt)}).RoadmapSignalReads()
			updatedAt, err := reads.LastUpdated(t.Context(), indicator)
			require.NoError(t, err)
			require.NotNil(t, updatedAt)
			assert.True(t, publishedAt.Equal(*updatedAt))

			unpublished := newTablesClient(t, &tablesFake{}).RoadmapSignalReads()
			updatedAt, err = unpublished.LastUpdated(t.Context(), indicator)
			require.NoError(t, err)
			assert.Nil(t, updatedAt)
		})
	}
}

func TestRoadmapSignalsRejectAnotherIndicator(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{}
	reads := newTablesClient(t, fake).RoadmapSignalReads()
	const indicator = indicatormodel.KeySeasonalYearEndSpike

	_, _, err := reads.ListRoadmapSignals(t.Context(), indicator, indicatormodel.RiskListFilter{Limit: 20})
	require.ErrorContains(t, err, "unsupported roadmap indicator")
	_, err = reads.ListRoadmapExport(t.Context(), indicator, indicatormodel.RiskListFilter{Limit: 20})
	require.ErrorContains(t, err, "unsupported roadmap indicator")
	_, err = reads.ListYears(t.Context(), indicator)
	require.ErrorContains(t, err, "unsupported roadmap indicator")
	_, err = reads.LastUpdated(t.Context(), indicator)
	require.ErrorContains(t, err, "unsupported roadmap indicator")
	assert.Empty(t, fake.queries)
}
