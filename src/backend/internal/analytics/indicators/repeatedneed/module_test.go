package repeatedneed_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/repeatedneed"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/query"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	first  = "200000000001"
	second = "200000000002"
)

// start is 1 March 2025 12:00 in Almaty.
var start = time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC)

// fixtures collects contracts and numbers them.
type fixtures struct {
	contracts []*analyticsv1.ContractSnapshot
}

// add appends a paid root contract of the customer, created the given time
// after start, with one planned item, and returns it for adjustment.
func (f *fixtures) add(customer, supplier string, after time.Duration) *analyticsv1.ContractSnapshot {
	id := int64(len(f.contracts) + 1)
	at := timestamppb.New(start.Add(after))
	snapshot := &analyticsv1.ContractSnapshot{
		Contract: &analyticsv1.Contract{
			Id: id, RootId: id, LastUpdateDate: at, Crdate: at, FinYear: 2025, RegionId: 7,
			CustomerBin: customer, SupplierBin: supplier, TrdBuyId: 9000 + id,
			TrdBuyNumberAnno: "ANNO-" + customer,
		},
		Plans: []*analyticsv1.ContractPlan{{
			Id: id * 10, RefEnstruCode: "172312.700.000000", RefUnitsCode: "796",
			DescRu: "Бумага", ExtraDescRu: "формат А4", Count: 10, Amount: 25_000, IsActive: true,
		}},
		Payments: []*analyticsv1.Payment{{Id: id * 100, PaySum: 1_000, PayDate: at}},
		Customer: &analyticsv1.Company{Pid: 1, Bin: customer, NameRu: "Заказчик " + customer},
	}
	if supplier != "" {
		snapshot.Supplier = &analyticsv1.Company{Pid: 2, Bin: supplier, NameRu: "Поставщик " + supplier}
	}
	f.contracts = append(f.contracts, snapshot)
	return snapshot
}

// pair adds two contracts of the customer for the same need, ten days apart,
// and returns the earlier and the later one.
func (f *fixtures) pair(customer string) (earlier, later *analyticsv1.ContractSnapshot) {
	return f.add(customer, first, 0), f.add(customer, second, 10*day)
}

const day = 24 * time.Hour

// compute returns the rows of every customer in anchor order.
func compute(t *testing.T, f *fixtures) map[string][]map[string]any {
	t.Helper()
	built := modtest.Run(t, modtest.Fixtures{Contracts: f.contracts}, modtest.Step{Module: repeatedneed.Module})
	byCustomer := make(map[string][]map[string]any)
	for _, row := range built.Rows(t, repeatedneed.Module.Tables[0]) {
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

func TestStepMakesEachLaterContractAnAnchor(t *testing.T) {
	f := &fixtures{}
	f.add("chain", first, 0)
	f.add("chain", second, 30*day)
	// 31 March 20:00 UTC is 1 April in Almaty.
	f.add("chain", first, 30*day+13*time.Hour)

	rows := compute(t, f)["chain"]
	if len(rows) != 2 {
		t.Fatalf("%d rows, want 2", len(rows))
	}
	byAnchor := make(map[int64]map[string]any)
	for _, row := range rows {
		anchor, _ := row["anchor_contract_id"].(int64)
		byAnchor[anchor] = row
	}

	expect(t, byAnchor[2], map[string]any{
		"customer_name":          "Заказчик chain",
		"ref_enstru_code":        "172312.700.000000",
		"ref_units_code":         "796",
		"normalized_description": "бумага формат а4",
		"quantity":               10.0,
		"allocated_sum":          25_000.0,
		"year":                   int64(2025),
		"region_id":              int64(7),
		"anchor_contract_date":   start.Add(30 * day),
		"contract_count":         int64(2),
		"supplier_count":         int64(2),
		"contract_ids":           []int64{2, 1},
		"supplier_bins":          []string{second, first},
		"supplier_names":         []string{"Поставщик " + second, "Поставщик " + first},
		"contract_months":        []int64{3},
		"trd_buy_ids":            []int64{9001, 9002},
		"trd_buy_number_annos":   []string{"ANNO-chain"},
	})
	// The anchor's supplier is listed once even when an earlier contract has it.
	expect(t, byAnchor[3], map[string]any{
		"contract_count":  int64(3),
		"supplier_count":  int64(2),
		"contract_ids":    []int64{3, 1, 2},
		"supplier_bins":   []string{first, second},
		"contract_months": []int64{3, 4},
	})
}

func TestStepLooksBackNinetyDays(t *testing.T) {
	f := &fixtures{}
	f.add("on-window", first, 0)
	f.add("on-window", second, 90*day)

	f.add("past-window", first, 0)
	f.add("past-window", second, 90*day+time.Second)

	// Contracts of one instant are ordered by identifier: the later
	// identifier is the anchor.
	f.add("same-instant", first, 0)
	f.add("same-instant", second, 0)

	rows := compute(t, f)
	expect(t, only(t, rows, "on-window"), map[string]any{"contract_ids": []int64{2, 1}})
	if len(rows["past-window"]) != 0 {
		t.Errorf("past-window: unexpected rows %v", rows["past-window"])
	}
	expect(t, only(t, rows, "same-instant"), map[string]any{"contract_ids": []int64{6, 5}})
}

func TestStepComparesTheWholeNeed(t *testing.T) {
	differences := map[string]func(later *analyticsv1.ContractSnapshot){
		"code":        func(later *analyticsv1.ContractSnapshot) { later.Plans[0].RefEnstruCode = "172312.700.000001" },
		"unit":        func(later *analyticsv1.ContractSnapshot) { later.Plans[0].RefUnitsCode = "778" },
		"description": func(later *analyticsv1.ContractSnapshot) { later.Plans[0].ExtraDescRu = "формат А3" },
		"quantity":    func(later *analyticsv1.ContractSnapshot) { later.Plans[0].Count = 10.000001 },
		"amount":      func(later *analyticsv1.ContractSnapshot) { later.Plans[0].Amount = 25_000.01 },
		"year":        func(later *analyticsv1.ContractSnapshot) { later.Contract.FinYear = 2026 },
		"customer":    func(later *analyticsv1.ContractSnapshot) { later.Contract.CustomerBin = "someone-else" },
		// A no-break space is not whitespace to the normalisation.
		"no-break-space": func(later *analyticsv1.ContractSnapshot) { later.Plans[0].ExtraDescRu = "формат А4" },
	}
	f := &fixtures{}
	for name, change := range differences {
		_, later := f.pair(name)
		change(later)
	}

	// Case, surrounding spaces, and runs of whitespace do not distinguish
	// descriptions; a quantity differing past the sixth decimal is the same.
	_, same := f.pair("same-need")
	same.Plans[0].DescRu, same.Plans[0].ExtraDescRu = "  БУМАГА \t\n", "формат  А4 "
	same.Plans[0].Count = 10.0000001
	_, breaks := f.pair("line-breaks")
	breaks.Plans[0].DescRu, breaks.Plans[0].ExtraDescRu = "\r\nБумага", "формат А4\r\n"

	rows := compute(t, f)
	for name := range differences {
		if len(rows[name]) != 0 {
			t.Errorf("%s: unexpected rows %v", name, rows[name])
		}
	}
	expect(t, only(t, rows, "same-need"), map[string]any{"normalized_description": "бумага формат а4"})
	expect(t, only(t, rows, "line-breaks"), map[string]any{"normalized_description": "бумага формат а4"})
}

func TestStepCountsOnlyPaidRootContractsAndCurrentPlans(t *testing.T) {
	// Each change makes the earlier contract ineligible, which leaves the
	// later one without a repetition.
	ineligible := map[string]func(earlier *analyticsv1.ContractSnapshot){
		"unpaid":           func(earlier *analyticsv1.ContractSnapshot) { earlier.Payments = nil },
		"refund-only":      func(earlier *analyticsv1.ContractSnapshot) { earlier.Payments[0].PaySum = -1_000 },
		"undated-payment":  func(earlier *analyticsv1.ContractSnapshot) { earlier.Payments[0].PayDate = nil },
		"amendment":        func(earlier *analyticsv1.ContractSnapshot) { earlier.Contract.ParentId = 999 },
		"not-root":         func(earlier *analyticsv1.ContractSnapshot) { earlier.Contract.RootId = 999 },
		"no-contract-date": func(earlier *analyticsv1.ContractSnapshot) { earlier.Contract.Crdate = nil },
		"deleted-plan":     func(earlier *analyticsv1.ContractSnapshot) { earlier.Plans[0].IsDeleted = true },
		"inactive-plan":    func(earlier *analyticsv1.ContractSnapshot) { earlier.Plans[0].IsActive = false },
		"no-code": func(earlier *analyticsv1.ContractSnapshot) {
			earlier.Plans[0].RefEnstruCode = ""
		},
		"no-description": func(earlier *analyticsv1.ContractSnapshot) {
			earlier.Plans[0].DescRu, earlier.Plans[0].ExtraDescRu = " ", ""
		},
		"blank-description": func(earlier *analyticsv1.ContractSnapshot) {
			earlier.Plans[0].DescRu, earlier.Plans[0].ExtraDescRu = "\r\n", ""
		},
	}
	f := &fixtures{}
	for name, change := range ineligible {
		earlier, later := f.pair(name)
		change(earlier)
		if name == "no-code" || name == "no-description" || name == "blank-description" {
			// Keep the later contract otherwise identical, so only the rule
			// under test separates them.
			change(later)
		}
	}

	// A need listed twice in one contract does not repeat itself, and counts
	// once as evidence.
	f.add("listed-twice-alone", first, 0).Plans = twice()
	f.add("listed-twice", first, 0).Plans = twice()
	f.add("listed-twice", second, 10*day)

	rows := compute(t, f)
	for name := range ineligible {
		if len(rows[name]) != 0 {
			t.Errorf("%s: unexpected rows %v", name, rows[name])
		}
	}
	if len(rows["listed-twice-alone"]) != 0 {
		t.Errorf("listed-twice-alone: unexpected rows %v", rows["listed-twice-alone"])
	}
	expect(t, only(t, rows, "listed-twice"), map[string]any{"contract_count": int64(2)})
}

func twice() []*analyticsv1.ContractPlan {
	plans := make([]*analyticsv1.ContractPlan, 0, 2)
	for id := int64(1); id <= 2; id++ {
		plans = append(plans, &analyticsv1.ContractPlan{
			Id: 5000 + id, RefEnstruCode: "172312.700.000000", RefUnitsCode: "796",
			DescRu: "Бумага", ExtraDescRu: "формат А4", Count: 10, Amount: 25_000, IsActive: true,
		})
	}
	return plans
}

func TestStepValuesPlannedItems(t *testing.T) {
	f := &fixtures{}

	// sum1 stands in for a missing amount.
	earlier, _ := f.pair("sum1")
	earlier.Plans[0].Amount, earlier.Plans[0].Sum1 = 0, 25_000

	// Then price times quantity, rounded to the cent: 199.99 x 3.5 = 699.965.
	earlier, later := f.pair("price-times-quantity")
	earlier.Plans[0].Amount, earlier.Plans[0].Price, earlier.Plans[0].Count = 0, 199.99, 3.5
	later.Plans[0].Amount, later.Plans[0].Count = 699.97, 3.5

	// A negative amount is not replaced, and the item is not counted.
	earlier, _ = f.pair("negative")
	earlier.Plans[0].Amount, earlier.Plans[0].Sum1 = -25_000, 25_000

	// Contracts without a supplier are evidence but not suppliers.
	earlier, later = f.pair("no-supplier")
	earlier.Contract.SupplierBin, earlier.Supplier = "", nil
	later.Contract.SupplierBin, later.Supplier = "", nil

	rows := compute(t, f)
	expect(t, only(t, rows, "sum1"), map[string]any{"allocated_sum": 25_000.0})
	expect(t, only(t, rows, "price-times-quantity"), map[string]any{"allocated_sum": 699.97, "quantity": 3.5})
	if len(rows["negative"]) != 0 {
		t.Errorf("negative: unexpected rows %v", rows["negative"])
	}
	expect(t, only(t, rows, "no-supplier"), map[string]any{
		"supplier_count": int64(0), "supplier_bins": []string{}, "contract_count": int64(2),
	})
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
		f.add("chain", first, 0)
		f.add("chain", second, 10*day)
		f.add("chain", first, 20*day)
		built := modtest.Run(t, modtest.Fixtures{Contracts: f.contracts}, modtest.Step{Module: repeatedneed.Module})
		return rowIDs(t, built.Rows(t, repeatedneed.Module.Tables[0]))
	}
	first, second := build(), build()
	if len(first) != 2 {
		t.Fatalf("%d rows, want 2", len(first))
	}
	if !slices.Equal(first, second) {
		t.Errorf("identifiers changed between builds of the same facts: %v, then %v", first, second)
	}
}

// The row is read by the region of its anchor, while an earlier contract of
// the same need may be of another region. A caller of the anchor's region must
// not learn of that contract from a search.
func TestARestrictedCallerDoesNotFindARowByAContractOfAnotherRegion(t *testing.T) {
	f := &fixtures{}
	hidden, anchor := f.add("regions", first, 0), f.add("regions", second, 40*day)
	hidden.Contract.RegionId, hidden.Contract.TrdBuyNumberAnno = 8, "HIDDEN-1"
	anchor.Contract.TrdBuyNumberAnno = "OWN-1"

	built := modtest.Run(t, modtest.Fixtures{Contracts: f.contracts}, modtest.Step{Module: repeatedneed.Module})
	table := repeatedneed.Module.Tables[0]
	for _, test := range []struct {
		column      string
		op          query.Operator
		own, hidden any
	}{
		{"contract_ids", query.StartsWith, "2", "1"},
		{"contract_ids", query.HasAny, int64(2), int64(1)},
		{"trd_buy_ids", query.HasAny, int64(9002), int64(9001)},
		{"trd_buy_number_annos", query.StartsWith, "own", "hidden"},
		{"supplier_bins", query.StartsWith, second, first},
		{"supplier_names", query.Contains, second, first},
		{"contract_months", query.HasAny, int64(4), int64(3)},
	} {
		if !built.Found(t, table, 7, query.Condition{Column: test.column, Op: test.op, Values: []any{test.own}}) {
			t.Errorf("%s: the caller's own contract does not find the row", test.column)
		}
		if built.Found(t, table, 7, query.Condition{Column: test.column, Op: test.op, Values: []any{test.hidden}}) {
			t.Errorf("%s: a contract of another region finds the row", test.column)
		}
	}
}

// company_indicator_counts reads which suppliers a caller of the row's region
// may be told of.
func TestStepListsTheSuppliersOfTheRowsRegion(t *testing.T) {
	const third = "200000000003"
	f := &fixtures{}
	f.add("regions", first, 0)
	f.add("regions", third, day).Contract.RegionId = 8
	f.add("regions", second, 10*day)

	built := modtest.Run(t, modtest.Fixtures{Contracts: f.contracts}, modtest.Step{Module: repeatedneed.Module})
	var all, own []string
	row := built.DB.QueryRow(t.Context(), built.DB.Render(
		"SELECT arraySort(supplier_bins), arraySort(region_supplier_bins) FROM ${build}.repeated_need WHERE anchor_contract_id = 3",
		built.BuildID))
	if err := row.Scan(&all, &own); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(all, []string{first, second, third}) || !slices.Equal(own, []string{first, second}) {
		t.Errorf("suppliers = %q, of the region = %q", all, own)
	}
}
