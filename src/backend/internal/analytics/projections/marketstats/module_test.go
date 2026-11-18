package marketstats_test

import (
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/marketstats"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

var params = map[string]float64{
	"indicator_sum_threshold":   10_000_000,
	"anomalous_price_min_price": 100_000,
	"min_year":                  2016,
	"max_year":                  2026,
}

// facts collects fixture contracts and gives each a new id.
type facts struct {
	contracts []*analyticsv1.ContractSnapshot
}

// add appends an original contract of 2025 in region 1 with a plain trade
// method and small sums, changed by change, and returns it.
func (f *facts) add(customer, supplier string, change func(*analyticsv1.ContractSnapshot)) *analyticsv1.ContractSnapshot {
	id := int64(len(f.contracts) + 1)
	at := timestamppb.New(time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC))
	snapshot := &analyticsv1.ContractSnapshot{
		Contract: &analyticsv1.Contract{
			Id: id, RootId: id, LastUpdateDate: at, Crdate: at,
			ContractSum: 100_000, FaktSum: 100_000, FinYear: 2025, RegionId: 1,
			CustomerBin: customer, SupplierBin: supplier, FaktTradeName: "Открытый конкурс",
		},
	}
	if change != nil {
		change(snapshot)
	}
	f.contracts = append(f.contracts, snapshot)
	return snapshot
}

func (f *facts) build(t *testing.T) *modtest.Built {
	t.Helper()
	return modtest.Run(t, modtest.Fixtures{Contracts: f.contracts},
		modtest.Step{Module: marketstats.Module, Params: params})
}

// years reads market_stats keyed by financial year.
func years(t *testing.T, built *modtest.Built) map[any]map[string]any {
	t.Helper()
	rows := make(map[any]map[string]any)
	for _, row := range built.Rows(t, marketstats.Module.Tables[0]) {
		rows[row["fin_year"]] = row
	}
	return rows
}

type regionYear struct{ region, year any }

// regions reads regional_trends keyed by region and financial year.
func regions(t *testing.T, built *modtest.Built) map[regionYear]map[string]any {
	t.Helper()
	rows := make(map[regionYear]map[string]any)
	for _, row := range built.Rows(t, marketstats.Module.Tables[1]) {
		rows[regionYear{row["region_id"], row["fin_year"]}] = row
	}
	return rows
}

func want(t *testing.T, row map[string]any, column string, value int64) {
	t.Helper()
	if row[column] != value {
		t.Errorf("%s: want %d, got %v (row %v)", column, value, row[column], row)
	}
}

func plan(id int64, price float64, change func(*analyticsv1.ContractPlan)) *analyticsv1.ContractPlan {
	p := &analyticsv1.ContractPlan{Id: id, Price: price, Count: 1, Amount: price, IsActive: true}
	if change != nil {
		change(p)
	}
	return p
}

func TestCountsEveryContractOfTheYearRangeIncludingAmendmentsAndDeleted(t *testing.T) {
	var f facts
	root := f.add("C1", "S1", nil)
	f.add("C1", "S1", func(s *analyticsv1.ContractSnapshot) {
		s.Contract.RootId, s.Contract.ParentId = root.Contract.Id, root.Contract.Id
	})
	f.add("C1", "S1", func(s *analyticsv1.ContractSnapshot) { s.Contract.Deleted = true })
	f.add("C2", "S1", func(s *analyticsv1.ContractSnapshot) { s.Contract.FinYear = 2016 })
	f.add("C2", "S1", func(s *analyticsv1.ContractSnapshot) { s.Contract.FinYear = 2026 })
	f.add("C2", "S1", func(s *analyticsv1.ContractSnapshot) { s.Contract.FinYear = 2015 })
	f.add("C2", "S1", func(s *analyticsv1.ContractSnapshot) { s.Contract.FinYear = 2027 })

	rows := years(t, f.build(t))
	if len(rows) != 3 {
		t.Fatalf("want years 2016, 2025, and 2026 only, got %v", rows)
	}
	want(t, rows[int64(2025)], "contract_count", 3)
	want(t, rows[int64(2016)], "contract_count", 1)
	want(t, rows[int64(2026)], "contract_count", 1)
}

func TestCountsDistinctSuppliersCustomersAndPairs(t *testing.T) {
	var f facts
	f.add("C1", "S1", nil)
	f.add("C1", "S1", nil)
	f.add("C1", "S2", nil)
	f.add("C2", "S1", nil)
	// A contract without a supplier BIN counts it as one more supplier and
	// pair, as PostgreSQL counts its empty BINs.
	f.add("C2", "", nil)

	row := years(t, f.build(t))[int64(2025)]
	want(t, row, "contract_count", 5)
	want(t, row, "unique_suppliers", 3)
	want(t, row, "unique_customers", 2)
	want(t, row, "unique_pairs_count", 4)
}

// totals reads market_totals keyed by its first and last year.
func totals(t *testing.T, built *modtest.Built) map[[2]any]map[string]any {
	t.Helper()
	rows := make(map[[2]any]map[string]any)
	for _, row := range built.Rows(t, marketstats.Module.Tables[2]) {
		rows[[2]any{row["from_year"], row["to_year"]}] = row
	}
	return rows
}

func TestTotalsCountEachOrganizationOnceAcrossTheYearsOfARange(t *testing.T) {
	var f facts
	inYear := func(year int32) func(*analyticsv1.ContractSnapshot) {
		return func(s *analyticsv1.ContractSnapshot) { s.Contract.FinYear = year }
	}
	f.add("C1", "S1", inYear(2020))
	f.add("C1", "S1", inYear(2021))
	f.add("C1", "S2", inYear(2021))
	f.add("C2", "S1", inYear(2023))
	f.add("C2", "S3", inYear(2025))
	// Outside the step's years.
	f.add("C9", "S9", inYear(2015))
	f.add("C9", "S9", inYear(2027))

	rows := totals(t, f.build(t))
	// 11 years, 2016 to 2026, make 66 ranges.
	if len(rows) != 66 {
		t.Fatalf("want 66 ranges, got %d", len(rows))
	}
	whole := rows[[2]any{int64(2016), int64(2026)}]
	want(t, whole, "unique_suppliers", 3)
	want(t, whole, "unique_customers", 2)
	// S1 and C1 appear in both years, S2 in one.
	early := rows[[2]any{int64(2020), int64(2021)}]
	want(t, early, "unique_suppliers", 2)
	want(t, early, "unique_customers", 1)
	// A range between the years of an organization still counts it.
	middle := rows[[2]any{int64(2022), int64(2024)}]
	want(t, middle, "unique_suppliers", 1)
	want(t, middle, "unique_customers", 1)
	// A range without contracts counts nobody.
	empty := rows[[2]any{int64(2016), int64(2019)}]
	want(t, empty, "unique_suppliers", 0)
	want(t, empty, "unique_customers", 0)
}

func TestCountsContractsReachingTheSumThresholdByEitherSum(t *testing.T) {
	var f facts
	f.add("C1", "S1", func(s *analyticsv1.ContractSnapshot) { s.Contract.ContractSum = 10_000_000 })
	f.add("C1", "S1", func(s *analyticsv1.ContractSnapshot) { s.Contract.FaktSum = 10_000_000 })
	f.add("C1", "S1", func(s *analyticsv1.ContractSnapshot) {
		s.Contract.ContractSum, s.Contract.FaktSum = 9_999_999.99, 9_999_999.99
	})

	want(t, years(t, f.build(t))[int64(2025)], "contracts_10m_count", 2)
}

func TestCountsDirectContractsByTradeMethodInAnyCase(t *testing.T) {
	var f facts
	for _, method := range []string{
		"Из одного источника по несостоявшимся закупкам",
		"Из одного источника путем прямого заключения договора",
		"ИЗ ОДНОГО ИСТОЧНИКА",
		"Прямой договор",
		"Открытый конкурс",
		"",
	} {
		f.add("C1", "S1", func(s *analyticsv1.ContractSnapshot) { s.Contract.FaktTradeName = method })
	}

	want(t, years(t, f.build(t))[int64(2025)], "direct_contracts_count", 4)
}

func TestCountsPlannedItemsFromThePriceThreshold(t *testing.T) {
	var f facts
	f.add("C1", "S1", func(s *analyticsv1.ContractSnapshot) {
		s.Plans = []*analyticsv1.ContractPlan{
			plan(1, 100_000, nil),
			plan(2, 99_999.99, nil),
			plan(3, 500_000, func(p *analyticsv1.ContractPlan) { p.IsDeleted = true }),
			plan(4, 500_000, func(p *analyticsv1.ContractPlan) { p.IsActive = false }),
		}
	})
	f.add("C1", "S1", func(s *analyticsv1.ContractSnapshot) {
		s.Contract.RegionId = 2
		s.Plans = []*analyticsv1.ContractPlan{plan(1, 200_000, nil)}
	})
	f.add("C1", "S1", func(s *analyticsv1.ContractSnapshot) {
		s.Contract.FinYear = 2015
		s.Plans = []*analyticsv1.ContractPlan{plan(1, 200_000, nil)}
	})

	built := f.build(t)
	// Deleted and inactive items count, as in PostgreSQL.
	want(t, years(t, built)[int64(2025)], "items_100k_count", 4)
	byRegion := regions(t, built)
	want(t, byRegion[regionYear{int64(1), int64(2025)}], "items_100k_count", 3)
	want(t, byRegion[regionYear{int64(2), int64(2025)}], "items_100k_count", 1)
}

func TestRegionalTrendsSplitByRegionAndLeaveOutContractsWithoutOne(t *testing.T) {
	var f facts
	f.add("C1", "S1", func(s *analyticsv1.ContractSnapshot) { s.Contract.ContractSum = 20_000_000 })
	f.add("C1", "S2", func(s *analyticsv1.ContractSnapshot) {
		s.Contract.FaktTradeName = "Из одного источника"
	})
	f.add("C1", "S1", func(s *analyticsv1.ContractSnapshot) { s.Contract.RegionId = 3 })
	f.add("C9", "S9", func(s *analyticsv1.ContractSnapshot) {
		s.Contract.RegionId = 0
		s.Plans = []*analyticsv1.ContractPlan{plan(1, 200_000, nil)}
	})

	built := f.build(t)
	byRegion := regions(t, built)
	if len(byRegion) != 2 {
		t.Fatalf("want regions 1 and 3, got %v", byRegion)
	}
	one := byRegion[regionYear{int64(1), int64(2025)}]
	want(t, one, "contracts_count", 2)
	want(t, one, "contracts_10m_count", 1)
	want(t, one, "direct_contracts_count", 1)
	want(t, one, "unique_pairs_count", 2)
	want(t, one, "items_100k_count", 0)
	want(t, byRegion[regionYear{int64(3), int64(2025)}], "unique_pairs_count", 1)

	// The country includes the contract without a region.
	country := years(t, built)[int64(2025)]
	want(t, country, "contract_count", 4)
	want(t, country, "items_100k_count", 1)
}
