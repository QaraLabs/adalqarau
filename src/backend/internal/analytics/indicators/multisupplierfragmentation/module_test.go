package multisupplierfragmentation_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/multisupplierfragmentation"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	direct      = "Из одного источника путем прямого заключения договора"
	directFood  = "Из одного источника путем прямого заключения договора по питанию обучающихся"
	competitive = "Запрос ценовых предложений"

	first  = "200000000001"
	second = "200000000002"
)

// almaty is the zone calendar days are taken in.
var almaty = time.FixedZone("Asia/Almaty", 5*60*60)

// noon returns 12:00 in Almaty on a day of 2025.
func noon(month time.Month, dayOfMonth int) time.Time {
	return time.Date(2025, month, dayOfMonth, 12, 0, 0, 0, almaty)
}

// fixtures collects contracts and numbers them.
type fixtures struct {
	contracts []*analyticsv1.ContractSnapshot
}

// add appends an eligible contract of the customer with one planned item of
// 100,000 and returns it for adjustment.
func (f *fixtures) add(customer, supplier string, created time.Time) *analyticsv1.ContractSnapshot {
	id := int64(len(f.contracts) + 1)
	at := timestamppb.New(created)
	snapshot := &analyticsv1.ContractSnapshot{
		Contract: &analyticsv1.Contract{
			Id: id, RootId: id, LastUpdateDate: at, Crdate: at, FinYear: 2025, RegionId: 7,
			CustomerBin: customer, SupplierBin: supplier, FaktTradeName: direct,
			RefContractYearTypeId: 1, RefContractTypeId: 1, ContractSum: 100_000,
			TrdBuyId: 9000 + id, TrdBuyNumberAnno: "ANNO-" + customer,
		},
		Plans: []*analyticsv1.ContractPlan{{
			Id: id * 10, RefEnstruCode: "172312.700.000000", RefUnitsCode: "796",
			DescRu: "Бумага", ExtraDescRu: "формат А4", Amount: 100_000, IsActive: true,
		}},
		Customer: &analyticsv1.Company{Pid: 1, Bin: customer, NameRu: "Заказчик " + customer},
	}
	if supplier != "" {
		snapshot.Supplier = &analyticsv1.Company{Pid: 2, Bin: supplier, NameRu: "Поставщик " + supplier}
	}
	f.contracts = append(f.contracts, snapshot)
	return snapshot
}

// pair adds two contracts of the customer for the same item from two
// suppliers, on 3 and 10 March, which qualifies on 10 March.
func (f *fixtures) pair(customer string) (earlier, later *analyticsv1.ContractSnapshot) {
	return f.add(customer, first, noon(time.March, 3)), f.add(customer, second, noon(time.March, 10))
}

// compute returns the rows of every customer.
func compute(t *testing.T, f *fixtures, minSum float64) map[string][]map[string]any {
	t.Helper()
	built := modtest.Run(t, modtest.Fixtures{Contracts: f.contracts}, modtest.Step{
		Module: multisupplierfragmentation.Module,
		Params: map[string]float64{
			"contract_fragmentation_min_sum": minSum,
			"contract_fragmentation_max_sum": 3_000_000,
		},
	})
	byCustomer := make(map[string][]map[string]any)
	for _, row := range built.Rows(t, multisupplierfragmentation.Module.Tables[0]) {
		customer, _ := row["customer_bin"].(string)
		byCustomer[customer] = append(byCustomer[customer], row)
	}
	return byCustomer
}

func expect(t *testing.T, row map[string]any, want map[string]any) {
	t.Helper()
	for column, value := range want {
		if !reflect.DeepEqual(row[column], value) {
			t.Errorf("%s = %#v, want %#v", column, row[column], value)
		}
	}
}

// only returns the single row of a customer.
func only(t *testing.T, rows map[string][]map[string]any, customer string) map[string]any {
	t.Helper()
	if len(rows[customer]) != 1 {
		t.Fatalf("%s: %d rows, want 1", customer, len(rows[customer]))
	}
	return rows[customer][0]
}

func expectNone(t *testing.T, rows map[string][]map[string]any, customers ...string) {
	t.Helper()
	for _, customer := range customers {
		if len(rows[customer]) != 0 {
			t.Errorf("%s: unexpected rows %v", customer, rows[customer])
		}
	}
}

func TestStepFlagsThreeContractsOrTwoSuppliersInAWindow(t *testing.T) {
	f := &fixtures{}
	// One supplier: the window qualifies only on the day of the third contract.
	f.add("three-contracts", first, noon(time.March, 20))
	f.add("three-contracts", first, noon(time.March, 25))
	f.add("three-contracts", first, noon(time.April, 5))

	f.add("two-contracts", first, noon(time.March, 3))
	f.add("two-contracts", first, noon(time.March, 10))

	f.pair("two-suppliers")

	// Contracts without a supplier are not suppliers.
	_, later := f.pair("no-supplier")
	later.Contract.SupplierBin, later.Supplier = "", nil

	rows := compute(t, f, 0)
	expectNone(t, rows, "two-contracts", "no-supplier")

	expect(t, only(t, rows, "three-contracts"), map[string]any{
		"evidence_key":           "43e3232f85e4218a2a4e937a6e4fae68",
		"customer_name":          "Заказчик three-contracts",
		"ref_enstru_code":        "172312.700.000000",
		"ref_units_code":         "796",
		"ref_enstru_name":        "Бумага — формат А4",
		"ref_enstru_desc":        "Бумага",
		"ref_enstru_extra_desc":  "формат А4",
		"normalized_description": "бумага формат а4",
		"fakt_trade_name":        direct,
		"region_id":              int64(7),
		"year":                   int64(2025),
		"month_start":            int64(3),
		"month_end":              int64(4),
		"window_start":           time.Date(2025, time.March, 7, 0, 0, 0, 0, almaty).UTC(),
		"window_end":             time.Date(2025, time.April, 5, 0, 0, 0, 0, almaty).UTC(),
		"total_sum":              300_000.0,
		"avg_month_sum":          100_000.0,
		"months_count":           int64(2),
		"contract_count":         int64(3),
		"supplier_count":         int64(1),
		"contract_ids":           []int64{1, 2, 3},
		"supplier_bins":          []string{first},
		"supplier_names":         []string{"Поставщик " + first},
		"contract_months":        []int64{3, 4},
		"trd_buy_ids":            []int64{9001, 9002, 9003},
		"trd_buy_number_annos":   []string{"ANNO-three-contracts"},
	})
	expect(t, only(t, rows, "two-suppliers"), map[string]any{
		"contract_count": int64(2),
		"supplier_count": int64(2),
		"supplier_bins":  []string{first, second},
		"window_end":     time.Date(2025, time.March, 10, 0, 0, 0, 0, almaty).UTC(),
	})
}

func TestStepWindowIsThirtyAlmatyDays(t *testing.T) {
	f := &fixtures{}
	// 2 March and 31 March in Almaty are 29 days apart: one window.
	f.add("inside", first, time.Date(2025, time.March, 2, 0, 1, 0, 0, almaty))
	f.add("inside", second, time.Date(2025, time.March, 31, 23, 59, 0, 0, almaty))
	// 1 March 23:59 and 31 March 00:01 in Almaty are 30 days apart, although
	// both instants fall on days 29 apart in UTC.
	f.add("outside", first, time.Date(2025, time.March, 1, 23, 59, 0, 0, almaty))
	f.add("outside", second, time.Date(2025, time.March, 31, 0, 1, 0, 0, almaty))
	// Every day with a contract closes its own window.
	f.add("two-windows", first, noon(time.March, 3))
	f.add("two-windows", second, noon(time.March, 10))
	f.add("two-windows", first, noon(time.April, 5))

	rows := compute(t, f, 0)
	expect(t, only(t, rows, "inside"), map[string]any{"contract_ids": []int64{1, 2}})
	expectNone(t, rows, "outside")
	if len(rows["two-windows"]) != 2 {
		t.Fatalf("two-windows: %d rows, want 2", len(rows["two-windows"]))
	}
}

func TestStepTakesSmallOneYearDirectAwardRootContracts(t *testing.T) {
	// Each change makes the earlier contract of a qualifying pair ineligible.
	ineligible := map[string]func(contract *analyticsv1.Contract){
		"amendment":        func(contract *analyticsv1.Contract) { contract.ParentId = 999 },
		"not-root":         func(contract *analyticsv1.Contract) { contract.RootId = 999 },
		"multi-year":       func(contract *analyticsv1.Contract) { contract.RefContractYearTypeId = 2 },
		"other-type":       func(contract *analyticsv1.Contract) { contract.RefContractTypeId = 2 },
		"competitive":      func(contract *analyticsv1.Contract) { contract.FaktTradeName = competitive },
		"no-contract-date": func(contract *analyticsv1.Contract) { contract.Crdate = nil },
		"deleted":          func(contract *analyticsv1.Contract) { contract.Deleted = true },
		"above-maximum": func(contract *analyticsv1.Contract) {
			contract.ContractSum, contract.FaktSum = 3_000_000.01, 3_000_000.01
		},
	}
	f := &fixtures{}
	for name, change := range ineligible {
		earlier, _ := f.pair(name)
		change(earlier.Contract)
	}

	// Exactly on the maximum, and above it by contract sum but not by actual
	// sum: either sum in range is enough.
	earlier, _ := f.pair("on-maximum")
	earlier.Contract.ContractSum, earlier.Contract.FaktSum = 3_000_000, 5_000_000
	earlier, _ = f.pair("actual-sum-in-range")
	earlier.Contract.ContractSum, earlier.Contract.FaktSum = 5_000_000, 2_000_000

	rows := compute(t, f, 0)
	for name := range ineligible {
		expectNone(t, rows, name)
	}
	only(t, rows, "on-maximum")
	only(t, rows, "actual-sum-in-range")
}

// The lower limit is 0 by default, and a sum the source does not have is stored
// as 0: such a sum must not bring a contract under the upper limit.
func TestASumTheSourceDoesNotHaveIsNotUnderTheLimit(t *testing.T) {
	cases := map[string]struct {
		signed, actual float64
		qualifies      bool
	}{
		"signed-below-no-actual":    {1_000_000, 0, true},
		"signed-above-no-actual":    {10_000_000, 0, false},
		"signed-above-actual-below": {10_000_000, 2_000_000, true},
		"signed-below-actual-above": {1_000_000, 10_000_000, true},
		"no-signed-actual-below":    {0, 2_000_000, true},
		"no-signed-actual-above":    {0, 10_000_000, false},
		"neither":                   {0, 0, false},
	}
	f := &fixtures{}
	for name, c := range cases {
		earlier, _ := f.pair(name)
		earlier.Contract.ContractSum, earlier.Contract.FaktSum = c.signed, c.actual
	}
	rows := compute(t, f, 0)
	for name, c := range cases {
		if c.qualifies {
			only(t, rows, name)
		} else {
			expectNone(t, rows, name)
		}
	}
}

func TestStepLeavesOutWithdrawnItems(t *testing.T) {
	withdrawn := map[string]func(plan *analyticsv1.ContractPlan){
		"deleted-item":  func(plan *analyticsv1.ContractPlan) { plan.IsDeleted = true },
		"inactive-item": func(plan *analyticsv1.ContractPlan) { plan.IsActive = false },
	}
	f := &fixtures{}
	for name, change := range withdrawn {
		earlier, _ := f.pair(name)
		change(earlier.Plans[0])
	}

	rows := compute(t, f, 0)
	for name := range withdrawn {
		expectNone(t, rows, name)
	}
}

func TestStepComparesTheWholeItem(t *testing.T) {
	differences := map[string]func(later *analyticsv1.ContractSnapshot){
		"code":        func(later *analyticsv1.ContractSnapshot) { later.Plans[0].RefEnstruCode = "172312.700.000001" },
		"unit":        func(later *analyticsv1.ContractSnapshot) { later.Plans[0].RefUnitsCode = "778" },
		"description": func(later *analyticsv1.ContractSnapshot) { later.Plans[0].ExtraDescRu = "формат А3" },
		"region":      func(later *analyticsv1.ContractSnapshot) { later.Contract.RegionId = 8 },
		"method":      func(later *analyticsv1.ContractSnapshot) { later.Contract.FaktTradeName = directFood },
		"customer":    func(later *analyticsv1.ContractSnapshot) { later.Contract.CustomerBin = "someone-else" },
		"no-code":     func(later *analyticsv1.ContractSnapshot) { later.Plans[0].RefEnstruCode = " " },
		"no-amount":   func(later *analyticsv1.ContractSnapshot) { later.Plans[0].Amount = 0 },
	}
	f := &fixtures{}
	for name, change := range differences {
		_, later := f.pair(name)
		change(later)
	}

	// Case, surrounding spaces, and runs of whitespace do not distinguish
	// descriptions.
	_, same := f.pair("same-item")
	same.Plans[0].DescRu, same.Plans[0].ExtraDescRu = "  БУМАГА \t", "формат  А4 "
	_, breaks := f.pair("line-breaks")
	breaks.Plans[0].DescRu, breaks.Plans[0].ExtraDescRu = "\r\nБумага", "формат А4\r\n"

	rows := compute(t, f, 0)
	for name := range differences {
		expectNone(t, rows, name)
	}
	only(t, rows, "same-item")
	only(t, rows, "line-breaks")
}

func TestStepSumsAContractsItemsPerSpelling(t *testing.T) {
	f := &fixtures{}
	// One spelling twice is one item of 110,000; with the other contract's
	// 100,000 the mean item is 105,000.
	earlier, _ := f.pair("one-spelling")
	earlier.Plans[0].Amount = 50_000
	earlier.Plans = append(earlier.Plans, &analyticsv1.ContractPlan{
		Id: 7001, RefEnstruCode: "172312.700.000000", RefUnitsCode: "796",
		DescRu: "Бумага", ExtraDescRu: "формат А4", Amount: 60_000, IsActive: true,
	})
	// Two spellings of one item are two items of the same contract: the mean
	// of 50,000, 60,000, and 100,000 is 70,000.
	earlier, _ = f.pair("two-spellings")
	earlier.Plans[0].Amount = 50_000
	earlier.Plans = append(earlier.Plans, &analyticsv1.ContractPlan{
		Id: 7002, RefEnstruCode: "172312.700.000000", RefUnitsCode: "796",
		DescRu: "бумага", ExtraDescRu: "формат А4", Amount: 60_000, IsActive: true,
	})
	// sum1 stands in for a missing amount, then price times quantity.
	earlier, later := f.pair("fallbacks")
	earlier.Plans[0].Amount, earlier.Plans[0].Sum1 = 0, 40_000
	later.Plans[0].Amount, later.Plans[0].Price, later.Plans[0].Count = 0, 10_000, 0.29

	rows := compute(t, f, 0)
	expect(t, only(t, rows, "one-spelling"), map[string]any{
		"total_sum": 210_000.0, "avg_month_sum": 105_000.0, "contract_count": int64(2),
	})
	expect(t, only(t, rows, "two-spellings"), map[string]any{
		"total_sum": 210_000.0, "avg_month_sum": 70_000.0, "contract_count": int64(2),
		"ref_enstru_desc": "бумага",
	})
	expect(t, only(t, rows, "fallbacks"), map[string]any{"total_sum": 42_900.0})
}

func TestStepAppliesTheMinimumSum(t *testing.T) {
	f := &fixtures{}
	// The minimum bounds each contract and the window's planned sum.
	earlier, later := f.pair("on-minimum")
	earlier.Plans[0].Amount, later.Plans[0].Amount = 60_000, 40_000

	earlier, later = f.pair("window-below")
	earlier.Plans[0].Amount, later.Plans[0].Amount = 60_000, 39_999.99

	earlier, _ = f.pair("contract-below")
	earlier.Contract.ContractSum = 99_999.99
	earlier.Plans[0].Amount = 500_000

	rows := compute(t, f, 100_000)
	expect(t, only(t, rows, "on-minimum"), map[string]any{"total_sum": 100_000.0})
	expectNone(t, rows, "window-below", "contract-below")
}

// rowIDs returns the identifier of every row in the order given. An
// identifier is a non-negative integer of at most 53 bits, so that a
// JavaScript number and a spreadsheet hold it exactly, and no two rows share
// one.
func rowIDs(t *testing.T, rows []map[string]any) []int64 {
	t.Helper()
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		id, ok := row["id"].(int64)
		if !ok || id < 0 || id >= 1<<53 {
			t.Fatalf("id = %v, want a non-negative integer of at most 53 bits", row["id"])
		}
		if slices.Contains(ids, id) {
			t.Fatalf("id %d is on more than one row", id)
		}
		ids = append(ids, id)
	}
	return ids
}

func TestRowsKeepADistinctIdentifierAcrossBuilds(t *testing.T) {
	build := func() []int64 {
		f := &fixtures{}
		f.pair("first")
		f.pair("second")
		built := modtest.Run(t, modtest.Fixtures{Contracts: f.contracts}, modtest.Step{
			Module: multisupplierfragmentation.Module,
			Params: map[string]float64{
				"contract_fragmentation_min_sum": 0,
				"contract_fragmentation_max_sum": 3_000_000,
			},
		})
		return rowIDs(t, built.Rows(t, multisupplierfragmentation.Module.Tables[0]))
	}
	first, second := build(), build()
	if len(first) != 2 {
		t.Fatalf("%d rows, want 2", len(first))
	}
	if !slices.Equal(first, second) {
		t.Errorf("identifiers changed between builds of the same facts: %v, then %v", first, second)
	}
}
