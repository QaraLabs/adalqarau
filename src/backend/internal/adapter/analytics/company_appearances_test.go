package analytics

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1/analyticsv1connect"
)

// companyAppearancesBIN is the company whose appearances the tests read.
const companyAppearancesBIN = "100"

// companyAppearancesPublished is when the build of the tests was published,
// and how an appearance dated by the build prints it.
var companyAppearancesPublished = time.Date(2026, 10, 13, 22, 35, 42, 500_000_000, time.UTC)

const companyAppearancesPublishedText = "2026-10-13 22:35:42.5+00"

// companyAppearancesContext is the context of a user assigned to the given
// regions, or to every region without any.
func companyAppearancesContext(t *testing.T, regionIDs ...int32) context.Context {
	t.Helper()
	return authctx.SetContextInfo(t.Context(), authctx.ContextInfo{Regions: region.FromInt32s(regionIDs)})
}

func companyAppearancesFake(tables map[string]tableRows) *tablesFake {
	return &tablesFake{tables: tables, publishedAt: timestamppb.New(companyAppearancesPublished)}
}

func companyAppearancesTimeCell(at time.Time) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(at)}}
}

func companyAppearancesTextsCell(values ...string) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Texts{Texts: &analyticsv1.TextList{Values: values}}}
}

func companyAppearancesIntegersCell(values ...int64) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Integers{Integers: &analyticsv1.IntegerList{Values: values}}}
}

// companyAppearancesWhere renders the clauses of a request, one text per
// clause, with the alternatives of a clause separated by " | ".
func companyAppearancesWhere(clauses []*analyticsv1.Clause) []string {
	rendered := make([]string, 0, len(clauses))
	for _, clause := range clauses {
		alternatives := make([]string, 0, len(clause.GetAnyOf()))
		for _, condition := range clause.GetAnyOf() {
			values := make([]string, 0, len(condition.GetValues()))
			for _, value := range condition.GetValues() {
				if _, isText := value.GetKind().(*analyticsv1.Value_Text); isText {
					values = append(values, value.GetText())
					continue
				}
				values = append(values, fmt.Sprint(value.GetInteger()))
			}
			operator := strings.TrimPrefix(condition.GetOp().String(), "OPERATOR_")
			alternatives = append(alternatives, condition.GetColumn()+" "+operator+" "+strings.Join(values, ","))
		}
		rendered = append(rendered, strings.Join(alternatives, " | "))
	}
	return rendered
}

func companyAppearancesOrder(orders []*analyticsv1.Order) []string {
	rendered := make([]string, 0, len(orders))
	for _, order := range orders {
		rendered = append(rendered,
			order.GetColumn()+" "+strings.TrimPrefix(order.GetDirection().String(), "SORT_DIRECTION_"))
	}
	return rendered
}

// companyAppearancesRow is a row in which the company is the customer of
// supplier 200 in 2025.
func companyAppearancesRow(idColumn string, id int64, more map[string]*analyticsv1.Cell) map[string]*analyticsv1.Cell {
	row := map[string]*analyticsv1.Cell{
		idColumn:       integerCell(id),
		"year":         integerCell(2025),
		"customer_bin": textCell(companyAppearancesBIN),
		"supplier_bin": textCell("200"),
	}
	maps.Copy(row, more)
	return row
}

func TestCompanyAppearancesOfOneIndicatorMapRequestAndFields(t *testing.T) {
	t.Parallel()

	const pair = "customer_bin IN 100 | supplier_bin IN 100"
	pairColumns := []string{"id", "year", "customer_bin", "supplier_bin"}
	dumpingRow := map[string]*analyticsv1.Cell{
		"dumping_percentage": numberCell(55.5),
		"total_planned_sum":  numberCell(200),
		"total_contract_sum": numberCell(89),
		"fakt_trade_name":    textCell("Аукцион"),
		"contract_date":      companyAppearancesTimeCell(time.Date(2025, 6, 30, 20, 0, 0, 0, time.UTC)),
	}
	dumping := companyindicators.DumpingContractAppearance{
		DumpingPercentage: 55.5, TotalPlannedSum: 200, TotalContractSum: 89, FaktTradeMethod: "Аукцион",
	}
	customerOf200 := func(id int64, createdAt string, details companyindicators.IndicatorDetails) companyindicators.IndicatorAppearance {
		return companyindicators.IndicatorAppearance{
			ID: id, Role: companyindicators.CompanyRoleCustomer, CounterpartyBIN: "200",
			Year: 2025, CreatedAt: createdAt, Details: details,
		}
	}

	tests := []struct {
		indicator   companyindicators.IndicatorType
		table       string
		row         map[string]*analyticsv1.Cell
		wantWhere   []string
		wantOrder   []string
		wantColumns []string
		want        companyindicators.IndicatorAppearance
	}{
		{
			indicator: companyindicators.IndicatorSuperDumping, table: "super_dumping",
			row:       companyAppearancesRow("id", 9, dumpingRow),
			wantWhere: []string{pair, "year IN 2025"}, wantOrder: []string{"year DESC", "id ASC"},
			wantColumns: append(append([]string{}, pairColumns...), "contract_date",
				"dumping_percentage", "total_planned_sum", "total_contract_sum", "fakt_trade_name"),
			want: customerOf200(9, "2025-06-30 20:00:00+00", dumping),
		},
		{
			indicator: companyindicators.IndicatorMinimalDumping, table: "minimal_dumping",
			row:       companyAppearancesRow("id", 10, dumpingRow),
			wantWhere: []string{pair, "year IN 2025"}, wantOrder: []string{"year DESC", "id ASC"},
			wantColumns: append(append([]string{}, pairColumns...), "contract_date",
				"dumping_percentage", "total_planned_sum", "total_contract_sum", "fakt_trade_name"),
			want: customerOf200(10, "2025-06-30 20:00:00+00", dumping),
		},
		{
			indicator: companyindicators.IndicatorContractSumIncrease, table: "contract_sum_increase",
			row: companyAppearancesRow("last_id", 77, map[string]*analyticsv1.Cell{
				"contract_sum_diff_percent": numberCell(35.5),
				"contract_count":            integerCell(3),
				"fakt_trade_name":           textCell("Конкурс"),
				"last_contract_date":        companyAppearancesTimeCell(time.Date(2025, 2, 25, 10, 32, 0, 0, time.UTC)),
			}),
			wantWhere: []string{pair, "year IN 2025"}, wantOrder: []string{"year DESC", "last_id ASC"},
			wantColumns: []string{
				"last_id", "year", "customer_bin", "supplier_bin", "last_contract_date",
				"contract_sum_diff_percent", "contract_count", "fakt_trade_name",
			},
			want: customerOf200(77, "2025-02-25 10:32:00+00", companyindicators.ContractDiffAppearance{
				ContractSumDiffPercent: 35.5, ContractCount: 3, FaktTradeMethod: "Конкурс",
			}),
		},
		{
			indicator: companyindicators.IndicatorContractFragmentation, table: "contract_fragmentation",
			row: companyAppearancesRow("id", 11, map[string]*analyticsv1.Cell{
				"ref_enstru_code": textCell("611011.200.000000"), "fakt_trade_name": textCell("Из одного источника"),
				"month_start": integerCell(10), "month_end": integerCell(12),
				"total_sum": numberCell(159243.81), "avg_month_sum": numberCell(53081.27),
				"months_count": integerCell(3), "contract_count": integerCell(5),
			}),
			wantWhere: []string{pair, "year IN 2025"}, wantOrder: []string{"year DESC", "id ASC"},
			wantColumns: append(append([]string{}, pairColumns...),
				"ref_enstru_code", "fakt_trade_name", "month_start", "month_end",
				"total_sum", "avg_month_sum", "months_count", "contract_count"),
			want: customerOf200(11, companyAppearancesPublishedText, companyindicators.ContractFragmentationAppearance{
				RefEnstruCode: "611011.200.000000", FaktTradeMethod: "Из одного источника",
				MonthStart: 10, MonthEnd: 12, TotalSum: 159243.81, AvgMonthSum: 53081.27,
				MonthsCount: 3, ContractCount: 5,
			}),
		},
		{
			// Shares are stored between 0 and 1 and shown as percentages.
			indicator: companyindicators.IndicatorPartnershipIntensity, table: "partnership_intensity",
			row: companyAppearancesRow("id", 12, map[string]*analyticsv1.Cell{
				"count": integerCell(13), "customer_percentage": numberCell(0.25), "supplier_percentage": numberCell(1),
			}),
			wantWhere: []string{pair, "year IN 2025"}, wantOrder: []string{"year DESC", "id ASC"},
			wantColumns: append(append([]string{}, pairColumns...),
				"count", "customer_percentage", "supplier_percentage"),
			want: customerOf200(12, "", companyindicators.CustomerSupplierPairAppearance{
				Count: 13, CustomerPercentage: 25, SupplierPercentage: 100,
			}),
		},
		{
			indicator: companyindicators.IndicatorAcceleratedPayments, table: "accelerated_payments",
			row: companyAppearancesRow("id", 13, map[string]*analyticsv1.Cell{
				"contract_number_sys": textCell("060240013504/250077/00"),
				"reference_date":      companyAppearancesTimeCell(time.Date(2025, 1, 29, 10, 22, 26, 0, time.UTC)),
				"pay_date":            companyAppearancesTimeCell(time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC)),
				"pay_sum":             numberCell(757600),
				"act_types":           companyAppearancesIntegersCell(1, 2),
				"fakt_trade_name":     textCell("Договор"),
			}),
			wantWhere: []string{pair, "year IN 2025"}, wantOrder: []string{"year DESC", "id ASC"},
			wantColumns: append(append([]string{}, pairColumns...),
				"contract_number_sys", "reference_date", "pay_date", "pay_sum", "act_types", "fakt_trade_name"),
			want: customerOf200(13, "", companyindicators.ProblematicContractAppearance{
				ContractNumberSys: "060240013504/250077/00",
				Crdate:            "2025-01-29 10:22:26+00", PayDate: "2025-01-31 00:00:00+00",
				ActTypes: []string{"1", "2"}, PaySum: 757600, FaktTradeMethod: "Договор",
			}),
		},
		{
			// Every anomaly has a deviation from its group; one from the
			// reference price is missing where there is none.
			indicator: companyindicators.IndicatorAnomalousPrices, table: "anomalous_prices",
			row: companyAppearancesRow("id", 14, map[string]*analyticsv1.Cell{
				"contract_id": integerCell(22229727), "ref_enstru_code": textCell("712019.000.000005"),
				"actual_price": numberCell(298044.6), "goszakup_deviation_pct": numberCell(212.2),
			}),
			wantWhere: []string{pair, "year IN 2025"}, wantOrder: []string{"year DESC", "id ASC"},
			wantColumns: append(append([]string{}, pairColumns...),
				"contract_id", "ref_enstru_code", "actual_price", "enstru_deviation_pct", "goszakup_deviation_pct"),
			want: customerOf200(14, "", companyindicators.AnomalousPricesAppearance{
				ContractID: 22229727, RefEnstruCode: "712019.000.000005", ActualPrice: 298044.6,
				GoszakupDeviationPct: new(212.2),
			}),
		},
		{
			indicator: companyindicators.IndicatorSeasonalYearEndSpike, table: "seasonal_year_end_spike",
			row: companyAppearancesRow("id", 15, map[string]*analyticsv1.Cell{
				"december_sum": numberCell(900), "total_sum": numberCell(1000), "december_share": numberCell(0.9),
				"december_payment_count": integerCell(3), "payment_count": integerCell(4),
			}),
			wantWhere: []string{pair, "year IN 2025"}, wantOrder: []string{"year DESC", "id ASC"},
			wantColumns: append(append([]string{}, pairColumns...),
				"december_sum", "total_sum", "december_share", "december_payment_count", "payment_count"),
			want: customerOf200(15, companyAppearancesPublishedText, companyindicators.SignalMetricsAppearance{
				Amounts: map[string]float64{"december_sum": 900, "total_sum": 1000},
				Shares:  map[string]float64{"december_share": 0.9},
				Counts:  map[string]int64{"december_payment_count": 3, "payment_count": 4},
			}),
		},
		{
			indicator: companyindicators.IndicatorDuplicatePlanCosts, table: "duplicate_plan_costs",
			row: companyAppearancesRow("id", 16, map[string]*analyticsv1.Cell{
				"duplicate_sum": numberCell(500), "duplicate_price": numberCell(250),
				"duplicate_count": integerCell(2), "ref_enstru_code": textCell("172211.900.000003"),
			}),
			wantWhere: []string{pair, "year IN 2025"}, wantOrder: []string{"year DESC", "id ASC"},
			wantColumns: append(append([]string{}, pairColumns...),
				"duplicate_sum", "duplicate_price", "duplicate_count", "ref_enstru_code"),
			want: customerOf200(16, companyAppearancesPublishedText, companyindicators.SignalMetricsAppearance{
				RefEnstruCode: "172211.900.000003",
				Amounts:       map[string]float64{"duplicate_sum": 500, "duplicate_price": 250},
				Shares:        map[string]float64{},
				Counts:        map[string]int64{"duplicate_count": 2},
			}),
		},
		{
			indicator: companyindicators.IndicatorUnitQuantityAnomalies, table: "unit_quantity_anomalies",
			// The comparison group is not a group of suppliers, so its size
			// has a key of its own; a missing average is left out.
			row: companyAppearancesRow("id", 17, map[string]*analyticsv1.Cell{
				"unit_price": numberCell(120), "group_size": integerCell(40), "ref_enstru_code": textCell("I"),
			}),
			wantWhere: []string{pair, "year IN 2025"}, wantOrder: []string{"year DESC", "id ASC"},
			wantColumns: append(append([]string{}, pairColumns...),
				"unit_price", "group_avg_unit_price", "group_size", "ref_enstru_code"),
			want: customerOf200(17, companyAppearancesPublishedText, companyindicators.SignalMetricsAppearance{
				RefEnstruCode: "I",
				Amounts:       map[string]float64{"unit_price": 120},
				Shares:        map[string]float64{},
				Counts:        map[string]int64{"comparison_group_size": 40},
			}),
		},
		{
			indicator: companyindicators.IndicatorDirectAwardConcentration, table: "direct_award_concentration",
			row: map[string]*analyticsv1.Cell{
				"id": integerCell(18), "fin_year": integerCell(2025),
				"customer_bin": textCell(companyAppearancesBIN), "supplier_bin": textCell("200"),
				"direct_amount": numberCell(7000), "supplier_share": numberCell(0.75),
				"direct_contract_count": integerCell(6), "ref_enstru_prefix": textCell("4321"),
			},
			wantWhere: []string{pair, "fin_year IN 2025"}, wantOrder: []string{"fin_year DESC", "id ASC"},
			wantColumns: []string{
				"id", "fin_year", "customer_bin", "supplier_bin",
				"direct_amount", "supplier_share", "direct_contract_count", "ref_enstru_prefix",
			},
			want: customerOf200(18, companyAppearancesPublishedText, companyindicators.SignalMetricsAppearance{
				RefEnstruCode: "4321",
				Amounts:       map[string]float64{"direct_amount": 7000},
				Shares:        map[string]float64{"supplier_share": 0.75},
				Counts:        map[string]int64{"direct_contract_count": 6},
			}),
		},
		{
			// The only supplier of the signal's contracts is the counterparty.
			indicator: companyindicators.IndicatorRepeatedNeed, table: "repeated_need",
			row: map[string]*analyticsv1.Cell{
				"id": integerCell(19), "year": integerCell(2025),
				"customer_bin": textCell(companyAppearancesBIN), "supplier_bins": companyAppearancesTextsCell("200"),
				"allocated_sum": numberCell(3000), "contract_count": integerCell(2), "supplier_count": integerCell(1),
				"ref_enstru_code": textCell("R"),
			},
			wantWhere: []string{"customer_bin IN 100 | supplier_bins HAS_ANY 100", "year IN 2025"},
			wantOrder: []string{"year DESC", "id ASC"},
			wantColumns: []string{
				"id", "year", "customer_bin", "supplier_bins",
				"allocated_sum", "contract_count", "supplier_count", "ref_enstru_code",
			},
			want: customerOf200(19, companyAppearancesPublishedText, companyindicators.SignalMetricsAppearance{
				RefEnstruCode: "R",
				Amounts:       map[string]float64{"allocated_sum": 3000},
				Shares:        map[string]float64{},
				Counts:        map[string]int64{"contract_count": 2, "supplier_count": 1},
			}),
		},
		{
			// The company is one of several suppliers of another customer.
			indicator: companyindicators.IndicatorMultiSupplierFragmentation, table: "multi_supplier_fragmentation",
			row: map[string]*analyticsv1.Cell{
				"id": integerCell(20), "year": integerCell(2025),
				"customer_bin":  textCell("300"),
				"supplier_bins": companyAppearancesTextsCell("200", companyAppearancesBIN),
				"total_sum":     numberCell(8000), "months_count": integerCell(3),
				"contract_count": integerCell(5), "supplier_count": integerCell(2),
			},
			wantWhere: []string{"customer_bin IN 100 | supplier_bins HAS_ANY 100", "year IN 2025"},
			wantOrder: []string{"year DESC", "id ASC"},
			wantColumns: []string{
				"id", "year", "customer_bin", "supplier_bins",
				"total_sum", "months_count", "contract_count", "supplier_count", "ref_enstru_code",
			},
			want: companyindicators.IndicatorAppearance{
				ID: 20, Role: companyindicators.CompanyRoleSupplier, CounterpartyBIN: "300",
				Year: 2025, CreatedAt: companyAppearancesPublishedText,
				Details: companyindicators.SignalMetricsAppearance{
					Amounts: map[string]float64{"total_sum": 8000},
					Shares:  map[string]float64{},
					Counts:  map[string]int64{"months_count": 3, "contract_count": 5, "supplier_count": 2},
				},
			},
		},
		{
			// The contract identifies the signal, as in the indicator's list.
			indicator: companyindicators.IndicatorPaymentWithoutAct, table: "payment_without_act",
			row: companyAppearancesRow("contract_id", 22056349, map[string]*analyticsv1.Cell{
				"contract_sum": numberCell(16190010), "paid_sum": numberCell(16190010), "paid_share": numberCell(1),
				"ref_enstru_code": textCell(""),
			}),
			wantWhere: []string{pair, "year IN 2025"}, wantOrder: []string{"year DESC", "contract_id ASC"},
			wantColumns: []string{
				"contract_id", "year", "customer_bin", "supplier_bin",
				"contract_sum", "paid_sum", "paid_share", "ref_enstru_code",
			},
			want: customerOf200(22056349, companyAppearancesPublishedText, companyindicators.SignalMetricsAppearance{
				Amounts: map[string]float64{"contract_sum": 16190010, "paid_sum": 16190010},
				Shares:  map[string]float64{"paid_share": 1},
				Counts:  map[string]int64{},
			}),
		},
		{
			// A signal has no customer and no year: the year asked for does
			// not filter, and the appearance carries none.
			indicator: companyindicators.IndicatorSharedSupplierContacts, table: "shared_supplier_contacts",
			row: map[string]*analyticsv1.Cell{
				"id": integerCell(21), "supplier_bin": textCell(companyAppearancesBIN), "group_size": integerCell(4),
			},
			wantWhere: []string{"supplier_bin IN 100"}, wantOrder: []string{"id ASC"},
			wantColumns: []string{"id", "supplier_bin", "group_size"},
			want: companyindicators.IndicatorAppearance{
				ID: 21, Role: companyindicators.CompanyRoleSupplier, CreatedAt: companyAppearancesPublishedText,
				Details: companyindicators.SignalMetricsAppearance{
					Amounts: map[string]float64{}, Shares: map[string]float64{},
					Counts: map[string]int64{"group_size": 4},
				},
			},
		},
	}
	// Joint bidders, the indicator of two sources, has a test of its own.
	singleSources := 0
	for _, source := range companyAppearanceSources {
		if len(companyAppearanceSourcesOf(source.indicator)) == 1 {
			singleSources++
		}
	}
	require.Len(t, tests, singleSources, "every served indicator of one source has a case")

	for _, test := range tests {
		t.Run(string(test.indicator), func(t *testing.T) {
			t.Parallel()
			fake := companyAppearancesFake(map[string]tableRows{test.table: {test.row}})
			reads := newTablesClient(t, fake).CompanyAppearanceReads()

			appearances, err := reads.GetCompanyIndicators(
				companyAppearancesContext(t), companyAppearancesBIN, 2025, &test.indicator, 20, 40)
			require.NoError(t, err)

			require.Len(t, fake.queries, 1)
			request := fake.queries[0]
			assert.Equal(t, test.table, request.GetTable())
			assert.True(t, request.GetScope().GetAllRegions())
			assert.False(t, request.GetDistinct())
			assert.Equal(t, test.wantWhere, companyAppearancesWhere(request.GetWhere()))
			assert.Equal(t, test.wantOrder, companyAppearancesOrder(request.GetOrderBy()))
			assert.Equal(t, test.wantColumns, request.GetColumns())
			assert.Equal(t, uint32(20), request.GetPage().GetLimit())
			assert.Equal(t, uint64(40), request.GetPage().GetOffset())

			// The fake pages like the analytics service, so the row is on the first page only.
			assert.Empty(t, appearances)
			appearances, err = reads.GetCompanyIndicators(
				companyAppearancesContext(t), companyAppearancesBIN, 2025, &test.indicator, 20, 0)
			require.NoError(t, err)
			test.want.IndicatorType = test.indicator
			assert.Equal(t, []companyindicators.IndicatorAppearance{test.want}, appearances)
		})
	}
}

func TestCompanyAppearancesMapMissingValuesAndTheSupplierRole(t *testing.T) {
	t.Parallel()
	fake := companyAppearancesFake(map[string]tableRows{
		"super_dumping": {
			// The company is the supplier; the contract has no date.
			{"id": integerCell(1), "year": integerCell(2024), "customer_bin": textCell("300"),
				"supplier_bin": textCell(companyAppearancesBIN)},
			{"id": integerCell(2)},
		},
		"accelerated_payments": {{"id": integerCell(3)}},
	})
	reads := newTablesClient(t, fake).CompanyAppearanceReads()
	ctx := companyAppearancesContext(t)

	indicator := companyindicators.IndicatorSuperDumping
	appearances, err := reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 0, &indicator, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, []companyindicators.IndicatorAppearance{
		{
			ID: 1, IndicatorType: indicator, Role: companyindicators.CompanyRoleSupplier, CounterpartyBIN: "300",
			Year: 2024, Details: companyindicators.DumpingContractAppearance{},
		},
		{
			ID: 2, IndicatorType: indicator, Role: companyindicators.CompanyRoleCustomer,
			Details: companyindicators.DumpingContractAppearance{},
		},
	}, appearances)
	// Every year: the year does not filter.
	assert.Equal(t, []string{"customer_bin IN 100 | supplier_bin IN 100"}, companyAppearancesWhere(fake.queries[0].GetWhere()))

	indicator = companyindicators.IndicatorAcceleratedPayments
	appearances, err = reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 0, &indicator, 10, 0)
	require.NoError(t, err)
	require.Len(t, appearances, 1)
	// A contract without acts has an empty list, never a missing one.
	assert.Equal(t, companyindicators.ProblematicContractAppearance{ActTypes: []string{}}, appearances[0].Details)
}

func TestCompanyAppearancesTravelInTheScopeOfTheUser(t *testing.T) {
	t.Parallel()
	fake := companyAppearancesFake(map[string]tableRows{
		"shared_supplier_contact_dimensions": {
			{"id": integerCell(21), "supplier_bin": textCell(companyAppearancesBIN)},
		},
	})
	reads := newTablesClient(t, fake).CompanyAppearanceReads()
	ctx := companyAppearancesContext(t, 4, 7)

	indicator := companyindicators.IndicatorSuperDumping
	_, err := reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 2025, &indicator, 10, 0)
	require.NoError(t, err)
	request := fake.queries[0]
	assert.False(t, request.GetScope().GetAllRegions())
	assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())
	assert.Empty(t, clausesOn(request.GetWhere(), "region_id"), "regions are not conditions")

	// A signal of shared contacts belongs to no region; a restricted user
	// reads the signals present in their regions in the year, each once.
	indicator = companyindicators.IndicatorSharedSupplierContacts
	appearances, err := reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 2025, &indicator, 10, 0)
	require.NoError(t, err)
	request = fake.queries[1]
	assert.Equal(t, "shared_supplier_contact_dimensions", request.GetTable())
	assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())
	assert.True(t, request.GetDistinct())
	assert.Equal(t, []string{"supplier_bin IN 100", "year IN 2025"}, companyAppearancesWhere(request.GetWhere()))
	assert.Equal(t, []string{"id ASC"}, companyAppearancesOrder(request.GetOrderBy()))
	// The group size is the same in every row of a signal, so the rows stay
	// one per signal.
	assert.Equal(t, []string{"id", "supplier_bin", "group_size"}, request.GetColumns())
	assert.Equal(t, []companyindicators.IndicatorAppearance{{
		ID: 21, IndicatorType: indicator, Role: companyindicators.CompanyRoleSupplier,
		CreatedAt: companyAppearancesPublishedText,
		Details: companyindicators.SignalMetricsAppearance{
			Amounts: map[string]float64{}, Shares: map[string]float64{}, Counts: map[string]int64{},
		},
	}}, appearances)

	// An export cannot be distinct, so every row is read in pages.
	_, err = reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 0, &indicator, 0, 0)
	require.NoError(t, err)
	assert.Empty(t, fake.exports)
	require.Len(t, fake.queries, 3)
	assert.Equal(t, uint32(maxPageSize), fake.queries[2].GetPage().GetLimit())
	assert.Equal(t, []string{"supplier_bin IN 100"}, companyAppearancesWhere(fake.queries[2].GetWhere()))
}

func TestCompanyAppearancesWithoutAUserScopeReadNothing(t *testing.T) {
	t.Parallel()
	fake := companyAppearancesFake(map[string]tableRows{"super_dumping": {companyAppearancesRow("id", 1, nil)}})
	reads := newTablesClient(t, fake).CompanyAppearanceReads()

	appearances, err := reads.GetCompanyIndicators(t.Context(), companyAppearancesBIN, 0, nil, 10, 0)
	require.NoError(t, err)
	assert.Empty(t, appearances)
	assert.Empty(t, fake.queries)
	assert.Empty(t, fake.exports)
}

func TestCompanyAppearancesOfAnIndicatorNotServedAreRefused(t *testing.T) {
	t.Parallel()
	fake := companyAppearancesFake(nil)
	reads := newTablesClient(t, fake).CompanyAppearanceReads()

	indicator := companyindicators.IndicatorType("unknown")
	_, err := reads.GetCompanyIndicators(companyAppearancesContext(t), companyAppearancesBIN, 0, &indicator, 10, 0)
	require.ErrorIs(t, err, ErrCompanyAppearancesNotServed)
	assert.Empty(t, fake.queries)

	assert.Empty(t, companyAppearanceSourcesOf(indicator))
	assert.Empty(t, companyAppearanceSourcesOf(companyindicators.IndicatorAll))
	// Every indicator of the company page is served, so the page never
	// needs PostgreSQL's indicator tables.
	for _, served := range []companyindicators.IndicatorType{
		companyindicators.IndicatorSuperDumping, companyindicators.IndicatorMinimalDumping,
		companyindicators.IndicatorContractSumIncrease, companyindicators.IndicatorContractFragmentation,
		companyindicators.IndicatorPartnershipIntensity, companyindicators.IndicatorAcceleratedPayments,
		companyindicators.IndicatorJointBidders, companyindicators.IndicatorAnomalousPrices,
		companyindicators.IndicatorSeasonalYearEndSpike, companyindicators.IndicatorDuplicatePlanCosts,
		companyindicators.IndicatorUnitQuantityAnomalies, companyindicators.IndicatorDirectAwardConcentration,
		companyindicators.IndicatorRepeatedNeed, companyindicators.IndicatorMultiSupplierFragmentation,
		companyindicators.IndicatorPaymentWithoutAct, companyindicators.IndicatorSharedSupplierContacts,
	} {
		assert.NotEmpty(t, companyAppearanceSourcesOf(served), served)
	}
}

// companyAppearancesGroup is a row of joint bidders in 2025 whose
// participants are the given BINs, the first with the smallest share.
func companyAppearancesGroup(id int64, bins ...string) map[string]*analyticsv1.Cell {
	row := map[string]*analyticsv1.Cell{
		"id": integerCell(id), "year": integerCell(2025),
		"joint_tender_count": integerCell(8), "max_percentage": numberCell(80),
	}
	for position, bin := range bins {
		suffix := fmt.Sprint(position + 1)
		row["participant_bin_"+suffix] = textCell(bin)
		row["participant_"+suffix+"_total"] = integerCell(int64(10 * (position + 1)))
		row["participant_"+suffix+"_percentage"] = numberCell(float64(60 + 10*position))
	}
	return row
}

func TestCompanyAppearancesOfJointBidders(t *testing.T) {
	t.Parallel()
	fake := companyAppearancesFake(map[string]tableRows{
		jointBiddersPairsTable: {
			companyAppearancesGroup(1, companyAppearancesBIN, "200"),
			companyAppearancesGroup(2, "300", companyAppearancesBIN),
		},
		jointBiddersTriplesTable: {
			companyAppearancesGroup(3, companyAppearancesBIN, "200", "300"),
			companyAppearancesGroup(4, "200", companyAppearancesBIN, "300"),
			companyAppearancesGroup(5, "200", "300", companyAppearancesBIN),
		},
	})
	reads := newTablesClient(t, fake).CompanyAppearanceReads()
	indicator := companyindicators.IndicatorJointBidders
	ctx := companyAppearancesContext(t, 4)

	// Pairs, then triples: a page of one year continues from one table into
	// the next.
	appearances, err := reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 2025, &indicator, 3, 1)
	require.NoError(t, err)
	require.Len(t, fake.queries, 2)
	for position, table := range []string{jointBiddersPairsTable, jointBiddersTriplesTable} {
		request := fake.queries[position]
		assert.Equal(t, table, request.GetTable())
		assert.Equal(t, []int32{4}, request.GetScope().GetAllowed().GetRegionIds())
		assert.Equal(t, []string{"year DESC", "id ASC"}, companyAppearancesOrder(request.GetOrderBy()))
	}
	assert.Equal(t, []string{
		"participant_bin_1 IN 100 | participant_bin_2 IN 100", "year IN 2025",
	}, companyAppearancesWhere(fake.queries[0].GetWhere()))
	assert.Equal(t, []string{
		"participant_bin_1 IN 100 | participant_bin_2 IN 100 | participant_bin_3 IN 100", "year IN 2025",
	}, companyAppearancesWhere(fake.queries[1].GetWhere()))
	assert.Equal(t, []string{
		"id", "year", "participant_bin_1", "participant_bin_2", "participant_bin_3",
		"joint_tender_count", "max_percentage",
		"participant_1_total", "participant_1_percentage",
		"participant_2_total", "participant_2_percentage",
		"participant_3_total", "participant_3_percentage",
	}, fake.queries[1].GetColumns())

	appearance := func(id int64, counterparty string, total int32, share, counterpartyShare float64) companyindicators.IndicatorAppearance {
		return companyindicators.IndicatorAppearance{
			ID: id, IndicatorType: indicator, Role: companyindicators.CompanyRoleTenderParticipant,
			CounterpartyBIN: counterparty, Year: 2025, CreatedAt: companyAppearancesPublishedText,
			Details: companyindicators.FrequentCobiddersAppearance{
				JointTenderCount: 8, ParticipantTotal: total, ParticipantPercentage: share,
				CounterpartyPercentage: counterpartyShare, MaxPercentage: 80,
			},
		}
	}
	assert.Equal(t, []companyindicators.IndicatorAppearance{
		// The company is the second of a pair.
		appearance(2, "300", 20, 70, 60),
		// The first of a triple: its counterparty is the second.
		appearance(3, "200", 10, 60, 70),
		// The second of a triple.
		appearance(4, "200", 20, 70, 60),
	}, appearances)

	// The third of a triple has the other two as counterparties and the
	// group's largest share as theirs.
	everything, err := reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 2025, &indicator, 0, 0)
	require.NoError(t, err)
	require.Len(t, everything, 5)
	assert.Equal(t, appearance(1, "200", 10, 60, 70), everything[0])
	assert.Equal(t, appearance(5, "200,300", 30, 80, 80), everything[4])

	// Every indicator together includes them.
	all, err := reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 2025, nil, 0, 0)
	require.NoError(t, err)
	assert.Equal(t, everything, all)
}

func TestCompanyAppearancesWithoutALimitReadEveryRowFromTheOffset(t *testing.T) {
	t.Parallel()
	fake := companyAppearancesFake(map[string]tableRows{"minimal_dumping": {
		companyAppearancesRow("id", 1, nil), companyAppearancesRow("id", 2, nil), companyAppearancesRow("id", 3, nil),
	}})
	reads := newTablesClient(t, fake).CompanyAppearanceReads()

	indicator := companyindicators.IndicatorMinimalDumping
	appearances, err := reads.GetCompanyIndicators(
		companyAppearancesContext(t, 4), companyAppearancesBIN, 2025, &indicator, 0, 1)
	require.NoError(t, err)

	assert.Empty(t, fake.queries)
	require.Len(t, fake.exports, 1)
	request := fake.exports[0]
	assert.Equal(t, "minimal_dumping", request.GetTable())
	assert.Equal(t, []int32{4}, request.GetScope().GetAllowed().GetRegionIds())
	assert.Equal(t, []string{"customer_bin IN 100 | supplier_bin IN 100", "year IN 2025"},
		companyAppearancesWhere(request.GetWhere()))
	assert.Equal(t, []string{"year DESC", "id ASC"}, companyAppearancesOrder(request.GetOrderBy()))
	assert.Contains(t, request.GetColumns(), "dumping_percentage")
	require.Len(t, appearances, 2)
	assert.Equal(t, int64(2), appearances[0].ID)
	assert.Equal(t, int64(3), appearances[1].ID)

	// No rows is an empty list, as PostgreSQL returns it.
	indicator = companyindicators.IndicatorSuperDumping
	appearances, err = reads.GetCompanyIndicators(companyAppearancesContext(t), companyAppearancesBIN, 0, &indicator, 0, 0)
	require.NoError(t, err)
	assert.NotNil(t, appearances)
	assert.Empty(t, appearances)
}

// companyAppearancesYearRow is a row of a pair table in the given year.
func companyAppearancesYearRow(idColumn, yearColumn string, id, year int64) map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		idColumn: integerCell(id), yearColumn: integerCell(year),
		"customer_bin": textCell(companyAppearancesBIN), "supplier_bin": textCell("200"),
	}
}

// companyAppearancesKeys names appearances by indicator, year, and id.
func companyAppearancesKeys(appearances []companyindicators.IndicatorAppearance) []string {
	keys := make([]string, 0, len(appearances))
	for _, appearance := range appearances {
		keys = append(keys, fmt.Sprintf("%s %d %d", appearance.IndicatorType, appearance.Year, appearance.ID))
	}
	return keys
}

func TestCompanyAppearancesOfEveryIndicatorAcrossYearsAreMergedNewestFirst(t *testing.T) {
	t.Parallel()
	fake := companyAppearancesFake(map[string]tableRows{
		"super_dumping": {
			companyAppearancesYearRow("id", "year", 5, 2025), companyAppearancesYearRow("id", "year", 7, 2024),
		},
		"minimal_dumping": {
			companyAppearancesYearRow("id", "year", 5, 2025), companyAppearancesYearRow("id", "year", 3, 2024),
		},
		"direct_award_concentration": {companyAppearancesYearRow("id", "fin_year", 4, 2025)},
		"shared_supplier_contacts":   {{"id": integerCell(1), "supplier_bin": textCell(companyAppearancesBIN)}},
		"contract_sum_increase":      {companyAppearancesYearRow("last_id", "year", 9, 2023)},
	})
	reads := newTablesClient(t, fake).CompanyAppearanceReads()
	ctx := companyAppearancesContext(t)

	all := companyindicators.IndicatorAll
	appearances, err := reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 0, &all, 4, 1)
	require.NoError(t, err)

	// Newest year first, then identifier, then indicator; an appearance
	// without a year comes last. The page is the second to fifth of them.
	assert.Equal(t, []string{
		"minimal_dumping 2025 5", "super_dumping 2025 5", "minimal_dumping 2024 3", "super_dumping 2024 7",
	}, companyAppearancesKeys(appearances))

	// Every source is asked for its first offset+limit rows.
	require.Len(t, fake.queries, len(companyAppearanceSources))
	wantTables := make([]string, 0, len(companyAppearanceSources))
	for _, source := range companyAppearanceSources {
		wantTables = append(wantTables, source.table)
	}
	gotTables := make([]string, 0, len(fake.queries))
	for _, request := range fake.queries {
		gotTables = append(gotTables, request.GetTable())
		assert.Equal(t, uint32(5), request.GetPage().GetLimit())
		assert.Zero(t, request.GetPage().GetOffset())
		assert.False(t, request.GetWithTotal())
	}
	assert.ElementsMatch(t, wantTables, gotTables)

	everything, err := reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 0, nil, 0, 0)
	require.NoError(t, err)
	assert.Equal(t, []string{
		"direct_award_concentration 2025 4", "minimal_dumping 2025 5", "super_dumping 2025 5",
		"minimal_dumping 2024 3", "super_dumping 2024 7", "contract_sum_increase 2023 9",
		"shared_supplier_contacts 0 1",
	}, companyAppearancesKeys(everything))
	assert.Len(t, fake.exports, len(companyAppearanceSources))

	beyond, err := reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 0, nil, 4, 50)
	require.NoError(t, err)
	assert.Empty(t, beyond)
}

func TestCompanyAppearancesOfEveryIndicatorInOneYearFollowEachOther(t *testing.T) {
	t.Parallel()
	fake := companyAppearancesFake(map[string]tableRows{
		"super_dumping": {
			companyAppearancesYearRow("id", "year", 1, 2025), companyAppearancesYearRow("id", "year", 2, 2025),
		},
		"contract_fragmentation": {
			companyAppearancesYearRow("id", "year", 3, 2025), companyAppearancesYearRow("id", "year", 4, 2025),
			companyAppearancesYearRow("id", "year", 5, 2025),
		},
		"unit_quantity_anomalies": {companyAppearancesYearRow("id", "year", 6, 2025)},
	})
	reads := newTablesClient(t, fake).CompanyAppearanceReads()
	ctx := companyAppearancesContext(t)

	// The page starts inside the first indicator and ends inside the next
	// one that has rows.
	appearances, err := reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 2025, nil, 3, 1)
	require.NoError(t, err)
	assert.Equal(t, []string{
		"super_dumping 2025 2", "contract_fragmentation 2025 3", "contract_fragmentation 2025 4",
	}, companyAppearancesKeys(appearances))

	// Indicators are read in page order with their totals, and no further
	// than the page needs.
	tables := make([]string, 0, len(fake.queries))
	for _, request := range fake.queries {
		tables = append(tables, request.GetTable())
		assert.True(t, request.GetWithTotal())
		assert.Equal(t, []string{"year IN 2025"}, companyAppearancesWhere(clausesOn(request.GetWhere(), "year")))
	}
	assert.Equal(t, []string{"super_dumping", "minimal_dumping", "contract_sum_increase", "contract_fragmentation"}, tables)
	assert.Equal(t, uint64(1), fake.queries[0].GetPage().GetOffset())
	assert.Equal(t, uint32(3), fake.queries[0].GetPage().GetLimit())
	assert.Zero(t, fake.queries[3].GetPage().GetOffset())
	assert.Equal(t, uint32(2), fake.queries[3].GetPage().GetLimit())

	// An offset past an indicator skips it by its total.
	appearances, err = reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 2025, nil, 10, 4)
	require.NoError(t, err)
	assert.Equal(t, []string{"contract_fragmentation 2025 5", "unit_quantity_anomalies 2025 6"},
		companyAppearancesKeys(appearances))

	// Without a limit every row of the year is returned, indicator by
	// indicator, whatever the offset.
	fake.queries = nil
	appearances, err = reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 2025, nil, 0, 3)
	require.NoError(t, err)
	assert.Equal(t, []string{
		"super_dumping 2025 1", "super_dumping 2025 2", "contract_fragmentation 2025 3",
		"contract_fragmentation 2025 4", "contract_fragmentation 2025 5", "unit_quantity_anomalies 2025 6",
	}, companyAppearancesKeys(appearances))
	assert.Empty(t, fake.queries)
}

func TestCompanyAppearancesPageLargerThanOneAnalyticsPage(t *testing.T) {
	t.Parallel()
	rows := make(tableRows, 0, maxPageSize+200)
	for id := range int64(maxPageSize + 200) {
		rows = append(rows, companyAppearancesYearRow("id", "year", id+1, 2025))
	}
	fake := companyAppearancesFake(map[string]tableRows{"super_dumping": rows})
	reads := newTablesClient(t, fake).CompanyAppearanceReads()

	appearances, err := reads.GetCompanyIndicators(
		companyAppearancesContext(t), companyAppearancesBIN, 2025, nil, maxPageSize+100, 50)
	require.NoError(t, err)
	require.Len(t, appearances, maxPageSize+100)
	assert.Equal(t, int64(51), appearances[0].ID)
	assert.Equal(t, int64(maxPageSize+150), appearances[len(appearances)-1].ID)
}

// companyAppearancesBuilds counts how often the published build is asked for.
type companyAppearancesBuilds struct {
	*tablesFake

	asked int
}

func (f *companyAppearancesBuilds) GetPublishedBuild(
	ctx context.Context,
	request *connect.Request[analyticsv1.GetPublishedBuildRequest],
) (*connect.Response[analyticsv1.GetPublishedBuildResponse], error) {
	f.asked++
	return f.tablesFake.GetPublishedBuild(ctx, request)
}

func TestCompanyAppearancesReadThePublishTimeOncePerCall(t *testing.T) {
	t.Parallel()
	fake := &companyAppearancesBuilds{tablesFake: companyAppearancesFake(map[string]tableRows{
		"seasonal_year_end_spike": {companyAppearancesRow("id", 1, nil), companyAppearancesRow("id", 2, nil)},
		"duplicate_plan_costs":    {companyAppearancesRow("id", 3, nil)},
		"super_dumping":           {companyAppearancesRow("id", 4, nil)},
	})}
	mux := http.NewServeMux()
	mux.Handle(analyticsv1connect.NewBuildServiceHandler(fake))
	mux.Handle(analyticsv1connect.NewReadServiceHandler(fake))
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	client, err := NewClient(server.URL, testToken)
	require.NoError(t, err)
	reads := client.CompanyAppearanceReads()
	ctx := companyAppearancesContext(t)

	appearances, err := reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 0, nil, 10, 0)
	require.NoError(t, err)
	require.Len(t, appearances, 4)
	assert.Equal(t, 1, fake.asked)
	for _, appearance := range appearances {
		// Rows dated by a contract keep their own date, here a missing one.
		want := companyAppearancesPublishedText
		if appearance.IndicatorType == companyindicators.IndicatorSuperDumping {
			want = ""
		}
		assert.Equal(t, want, appearance.CreatedAt, appearance.IndicatorType)
	}

	// An indicator dated by its contracts does not need the build.
	indicator := companyindicators.IndicatorSuperDumping
	_, err = reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 0, &indicator, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, fake.asked)

	// Before anything is published there is no date to give.
	fake.publishedAt = nil
	indicator = companyindicators.IndicatorDuplicatePlanCosts
	appearances, err = reads.GetCompanyIndicators(ctx, companyAppearancesBIN, 0, &indicator, 10, 0)
	require.NoError(t, err)
	require.Len(t, appearances, 1)
	assert.Empty(t, appearances[0].CreatedAt)
}

func TestCompanyAppearanceSupplierOfSeveral(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		bins []string
		want string
	}{
		{"the company among several", []string{"200", "100", "300"}, "100"},
		{"the only supplier", []string{"200"}, "200"},
		{"the only supplier, repeated and with blanks", []string{"", "200", "200"}, "200"},
		{"several other suppliers", []string{"200", "300"}, ""},
		{"no supplier", nil, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, test.want, companyAppearanceSupplier(test.bins, "100"))
		})
	}
}

// TestCompanyAppearancesAgainstLiveAnalytics reads the appearances of real
// companies from a running analytics service whose published build holds real data. The
// fakes accept any table, column, and operator; only the real reader rejects
// a request that names a column a module does not declare or applies an
// operator to the wrong kind of column.
//
// It is read-only. It runs when ANALYTICS_LIVE_READS_URL and ANALYTICS_LIVE_TOKEN are
// set.
func TestCompanyAppearancesAgainstLiveAnalytics(t *testing.T) {
	baseURL, token := os.Getenv("ANALYTICS_LIVE_READS_URL"), os.Getenv("ANALYTICS_LIVE_TOKEN")
	if baseURL == "" || token == "" {
		t.Skip("set ANALYTICS_LIVE_READS_URL and ANALYTICS_LIVE_TOKEN to read from a running analytics service")
	}
	client, err := NewClient(baseURL, token)
	require.NoError(t, err)
	reads := client.CompanyAppearanceReads()
	everyRegion := companyAppearancesContext(t)
	someRegions := companyAppearancesContext(t, 1, 2, 7)

	var busiest string
	for _, source := range companyAppearanceSources {
		t.Run(source.table, func(t *testing.T) {
			// A company of the indicator's own first rows, in any role.
			page, queryErr := client.query(t.Context(), &analyticsv1.QueryRequest{
				Table: source.table, Scope: allRegions(), Page: &analyticsv1.Page{Limit: 1},
			})
			require.NoError(t, queryErr)
			if len(page.records) == 0 {
				t.Skipf("the published build has no rows of %s", source.table)
			}
			row := page.records[0]
			bins := []string{row.text(source.customer), row.text(source.supplier)}
			if source.suppliers != "" {
				bins = append(bins, row.texts(source.suppliers)...)
			}
			for _, column := range source.participants {
				bins = append(bins, row.text(column))
			}

			found := 0
			for _, bin := range bins[:min(len(bins), 4)] {
				if bin == "" {
					continue
				}
				found++
				if busiest == "" {
					busiest = bin
				}
				paged, readErr := reads.GetCompanyIndicators(everyRegion, bin, 0, &source.indicator, 5, 0)
				require.NoError(t, readErr)
				require.NotEmpty(t, paged, "company %s appears in a row of %s", bin, source.table)
				for _, appearance := range paged {
					assert.Equal(t, source.indicator, appearance.IndicatorType)
					assert.NotZero(t, appearance.ID)
					assert.NotEqual(t, companyindicators.CompanyRoleUnspecified, appearance.Role)
					if source.calculated {
						assert.NotEmpty(t, appearance.CreatedAt)
					}
				}

				// Every row, and the same rows page by page.
				everything, readErr := reads.GetCompanyIndicators(everyRegion, bin, 0, &source.indicator, 0, 0)
				require.NoError(t, readErr)
				assert.Equal(t, paged, everything[:len(paged)])
				second, readErr := reads.GetCompanyIndicators(everyRegion, bin, 0, &source.indicator, 5, 1)
				require.NoError(t, readErr)
				assert.Equal(t, everything[1:min(6, len(everything))], second)

				// One year and a restricted scope are accepted.
				_, readErr = reads.GetCompanyIndicators(everyRegion, bin, 2025, &source.indicator, 5, 0)
				require.NoError(t, readErr)
				_, readErr = reads.GetCompanyIndicators(someRegions, bin, 2025, &source.indicator, 5, 0)
				require.NoError(t, readErr)
				_, readErr = reads.GetCompanyIndicators(someRegions, bin, 0, &source.indicator, 0, 0)
				require.NoError(t, readErr)
			}
			require.NotZero(t, found, "a row of %s names a company", source.table)
		})
	}

	t.Run("every indicator", func(t *testing.T) {
		if busiest == "" {
			t.Skip("the published build has no indicator rows")
		}
		for _, ctx := range []context.Context{everyRegion, someRegions} {
			for _, year := range []int32{0, 2025} {
				everything, readErr := reads.GetCompanyIndicators(ctx, busiest, year, nil, 0, 0)
				require.NoError(t, readErr)
				// The first pages follow each other without a gap or a repeat.
				var paged []companyindicators.IndicatorAppearance
				for offset := uint64(0); offset < 70; offset += 7 {
					page, pageErr := reads.GetCompanyIndicators(ctx, busiest, year, nil, 7, offset)
					require.NoError(t, pageErr)
					paged = append(paged, page...)
					if len(page) < 7 {
						break
					}
				}
				assert.Equal(t, everything[:min(70, len(everything))], paged, "year %d", year)
			}
		}
		everything, readErr := reads.GetCompanyIndicators(everyRegion, busiest, 0, nil, 0, 0)
		require.NoError(t, readErr)
		assert.NotEmpty(t, everything)
	})
}
