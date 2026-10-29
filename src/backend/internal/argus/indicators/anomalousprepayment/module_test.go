package anomalousprepayment_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/anomalousprepayment"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
)

// created is when the fixture contracts were created: noon in Almaty.
var created = time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC)

// testParams compare groups of at least six items and report a prepayment of
// at least 50 that lies four scaled deviations above the group median. With
// four deviations a two-decimal prepayment can sit exactly on the threshold:
// 4 * 1.4826 * 12.5 = 74.13.
var testParams = map[string]float64{
	"min_group_size":           6,
	"minimum_prepayment":       50,
	"early_payment_days":       15,
	"minimum_robust_deviation": 4,
}

const method = "Открытый конкурс"

func stamp(at time.Time) *timestamppb.Timestamp { return timestamppb.New(at) }

func days(n int) time.Duration { return time.Duration(n) * 24 * time.Hour }

// root is a root contract without planned items.
func root(id int64) *argusv1.ContractSnapshot {
	return &argusv1.ContractSnapshot{
		Contract: &argusv1.Contract{
			Id: id, RootId: id, LastUpdateDate: stamp(created), Crdate: stamp(created),
			ContractSum: 100_000, FinYear: 2025, RegionId: 7,
			CustomerBin: "100000000001", SupplierBin: "200000000001",
			FaktTradeName: method, TrdBuyId: 9000 + id, TrdBuyNumberAnno: "ANNO-1",
		},
		Customer: &argusv1.Company{Pid: 1, Bin: "100000000001", NameRu: "Акимат"},
		Supplier: &argusv1.Company{Pid: 2, Bin: "200000000001", NameRu: "ТОО Ромашка"},
	}
}

// item is one planned item of a scenario. It belongs to the scenario's
// contract unless elsewhere moves it to a contract of its own.
type item struct {
	prepayment float64
	change     func(*argusv1.ContractPlan)
	elsewhere  func(*argusv1.Contract)
}

func items(prepayments ...float64) []item {
	all := make([]item, 0, len(prepayments))
	for _, prepayment := range prepayments {
		all = append(all, item{prepayment: prepayment})
	}
	return all
}

// scenario is one group: planned items that share a subject code of their
// own. want lists the positions of the items that must be reported.
type scenario struct {
	name  string
	items []item
	want  []int
}

// contracts builds the scenario. The main contract is base and the planned
// item at position i is base+i, in whichever contract it lives.
func (s scenario) contracts(base int64) []*argusv1.ContractSnapshot {
	code := "code-" + s.name
	main := root(base)
	all := []*argusv1.ContractSnapshot{main}
	for i, it := range s.items {
		plan := &argusv1.ContractPlan{
			Id: base + int64(i), RefEnstruCode: code, RefUnitsCode: "796",
			Prepayment: it.prepayment, Amount: 1_000, IsActive: true,
		}
		if it.change != nil {
			it.change(plan)
		}
		if it.elsewhere == nil {
			main.Plans = append(main.Plans, plan)
			continue
		}
		other := root(base + 50 + int64(i))
		it.elsewhere(other.GetContract())
		other.Plans = []*argusv1.ContractPlan{plan}
		all = append(all, other)
	}
	return all
}

func compute(t *testing.T, contracts []*argusv1.ContractSnapshot) []map[string]any {
	t.Helper()
	built := modtest.Run(t, modtest.Fixtures{Contracts: contracts}, modtest.Step{
		Module: anomalousprepayment.Module,
		Params: testParams,
	})
	return built.Rows(t, anomalousprepayment.Module.Tables[0])
}

func TestReportsOnlyHighPrepaymentsFarAboveTheirGroup(t *testing.T) {
	// A group of six with median 20 whose last item lies far above it; five
	// items would be too few.
	spread := func(first item) []item {
		return append([]item{first}, items(20, 20, 20, 30, 99)...)
	}
	changed := func(change func(*argusv1.ContractPlan)) item {
		return item{prepayment: 10, change: change}
	}
	moved := func(elsewhere func(*argusv1.Contract)) item {
		return item{prepayment: 10, elsewhere: elsewhere}
	}

	scenarios := []scenario{
		// Median 20, deviation 12.5: the threshold is 20 + 74.13.
		{name: "exactly on the deviation threshold", items: items(5, 10, 20, 20, 45, 94.13), want: []int{5}},
		{name: "a hundredth under the deviation threshold", items: items(5, 10, 20, 20, 45, 94.12)},
		{name: "group of six", items: spread(item{prepayment: 10}), want: []int{5}},
		{name: "group of five", items: items(10, 20, 20, 30, 99)},
		// Median 2, deviation 1: both high items are far out, one is too low.
		{name: "prepayment on and under the minimum", items: items(1, 2, 2, 2, 3, 49.99, 50), want: []int{6}},
		{name: "group without spread has no scale", items: items(30, 30, 30, 30, 30, 100)},
		// Median 30.5 between the two middle items, deviation 1.5.
		{name: "median between two items", items: items(28, 29, 30, 31, 32, 99), want: []int{5}},
		{name: "several items of one group", items: items(10, 20, 20, 20, 30, 99, 80), want: []int{5, 6}},
		{
			name:  "code is compared without surrounding spaces",
			items: spread(changed(func(p *argusv1.ContractPlan) { p.RefEnstruCode = "  " + p.GetRefEnstruCode() + " " })),
			want:  []int{5},
		},
		{name: "inactive item is not compared", items: spread(changed(func(p *argusv1.ContractPlan) { p.IsActive = false }))},
		{name: "deleted item is not compared", items: spread(changed(func(p *argusv1.ContractPlan) { p.IsDeleted = true }))},
		{name: "item without prepayment is not compared", items: spread(changed(func(p *argusv1.ContractPlan) { p.Prepayment = 0 }))},
		{name: "item without a code is not compared", items: spread(changed(func(p *argusv1.ContractPlan) { p.RefEnstruCode = " " }))},
		{
			name: "item of an amendment is not compared",
			items: spread(moved(func(c *argusv1.Contract) {
				c.RootId = c.GetId() - 50
				c.ParentId = c.GetId() - 50
			})),
		},
		{name: "item of another method is not compared", items: spread(moved(func(c *argusv1.Contract) { c.FaktTradeName = "Запрос ценовых предложений" }))},
		{name: "item of another year is not compared", items: spread(moved(func(c *argusv1.Contract) { c.FinYear = 2024 }))},
		{name: "item of another contract is compared", items: spread(moved(func(*argusv1.Contract) {})), want: []int{5}},
	}

	var contracts []*argusv1.ContractSnapshot
	want := make(map[int64]string)
	names := make(map[int64]string)
	for i, s := range scenarios {
		base := int64(i+1) * 100
		contracts = append(contracts, s.contracts(base)...)
		for position := range s.items {
			names[base+int64(position)] = s.name
		}
		for _, position := range s.want {
			want[base+int64(position)] = s.name
		}
	}

	got := make(map[int64]bool)
	for _, row := range compute(t, contracts) {
		id, _ := row["contract_plan_id"].(int64)
		got[id] = true
		if _, ok := want[id]; !ok {
			t.Errorf("item %d reported (%s), want it left out", id, names[id])
		}
	}
	for id, name := range want {
		if !got[id] {
			t.Errorf("item %d not reported (%s)", id, name)
		}
	}
}

func TestRowCarriesGroupStatisticsAndDimensions(t *testing.T) {
	s := scenario{name: "row", items: items(28, 29, 30, 31, 32, 99)}
	s.items[5].change = func(p *argusv1.ContractPlan) {
		p.Amount = 250_000.5
		p.RefUnitsCode = "166"
		p.DescRu = "Бумага"
	}
	rows := compute(t, s.contracts(100))
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	row := rows[0]

	wantValues := map[string]any{
		"contract_id":                 int64(100),
		"contract_plan_id":            int64(105),
		"customer_bin":                "100000000001",
		"customer_name":               "Акимат",
		"supplier_bin":                "200000000001",
		"supplier_name":               "ТОО Ромашка",
		"year":                        int64(2025),
		"region_id":                   int64(7),
		"fakt_trade_name":             method,
		"ref_enstru_code":             "code-row",
		"ref_enstru_name":             "Бумага",
		"ref_units_code":              "166",
		"prepayment_percentage":       99.0,
		"plan_amount":                 250_000.5,
		"group_size":                  int64(6),
		"group_max_prepayment":        99.0,
		"group_median_prepayment":     30.5,
		"group_mad_prepayment":        1.5,
		"robust_deviation":            68.5 / (1.4826 * 1.5),
		"first_payment_within_window": false,
		"trd_buy_id":                  int64(9100),
		"trd_buy_number_anno":         "ANNO-1",
	}
	for column, want := range wantValues {
		if number, isNumber := want.(float64); isNumber {
			if got, _ := row[column].(float64); math.Abs(got-number) > 1e-9 {
				t.Errorf("%s = %v, want %v", column, row[column], want)
			}
			continue
		}
		if row[column] != want {
			t.Errorf("%s = %v, want %v", column, row[column], want)
		}
	}
	if got, _ := row["contract_date"].(time.Time); !got.Equal(created) {
		t.Errorf("contract_date = %v, want %v", row["contract_date"], created)
	}
}

func TestPlanAmountFallsBackToOtherSumsAndThenToPriceTimesQuantity(t *testing.T) {
	cases := []struct {
		name   string
		change func(*argusv1.ContractPlan)
		want   float64
	}{
		{name: "amount", change: func(p *argusv1.ContractPlan) { p.Amount, p.Sum1, p.Price, p.Count = 700, 800, 30, 3 }, want: 700},
		{name: "other sum", change: func(p *argusv1.ContractPlan) { p.Amount, p.Sum1, p.Price, p.Count = 0, 800, 30, 3 }, want: 800},
		{name: "price times quantity", change: func(p *argusv1.ContractPlan) { p.Amount, p.Sum1, p.Price, p.Count = 0, 0, 30.5, 2.5 }, want: 76.25},
		{name: "nothing", change: func(p *argusv1.ContractPlan) { p.Amount = 0 }, want: 0},
	}
	var contracts []*argusv1.ContractSnapshot
	for i, c := range cases {
		s := scenario{name: c.name, items: items(10, 20, 20, 20, 30, 99)}
		s.items[5].change = c.change
		contracts = append(contracts, s.contracts(int64(i+1)*100)...)
	}
	rows := compute(t, contracts)
	if len(rows) != len(cases) {
		t.Fatalf("got %d rows, want %d", len(rows), len(cases))
	}
	for i, c := range cases {
		if got, _ := rows[i]["plan_amount"].(float64); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%s: plan_amount = %v, want %v", c.name, rows[i]["plan_amount"], c.want)
		}
	}
}

func TestMarksFirstPositivePaymentWithinTheWindowAfterSigning(t *testing.T) {
	signed := created.Add(days(3))
	pay := func(at time.Time, sum float64) *argusv1.Payment {
		return &argusv1.Payment{Id: at.Unix(), PaySum: sum, PayDate: stamp(at)}
	}
	cases := []struct {
		name     string
		signed   bool
		payments []*argusv1.Payment
		want     bool
	}{
		{name: "never paid"},
		{name: "paid at the creation instant", payments: []*argusv1.Payment{pay(created, 100)}, want: true},
		{name: "paid a second before creation", payments: []*argusv1.Payment{pay(created.Add(-time.Second), 100)}},
		{name: "paid exactly when the window closes", payments: []*argusv1.Payment{pay(created.Add(days(15)), 100)}, want: true},
		{name: "paid a second after the window closes", payments: []*argusv1.Payment{pay(created.Add(days(15)+time.Second), 100)}},
		{name: "window counts from the signing date", signed: true, payments: []*argusv1.Payment{pay(signed.Add(days(15)), 100)}, want: true},
		{name: "paid after creation but before signing", signed: true, payments: []*argusv1.Payment{pay(created.Add(days(1)), 100)}},
		{
			name:     "refund inside the window is not a payment",
			payments: []*argusv1.Payment{pay(created.Add(days(1)), -100), pay(created.Add(days(40)), 100)},
		},
		{
			name:     "first payment decides, not a later one",
			payments: []*argusv1.Payment{pay(created.Add(-days(1)), 100), pay(created.Add(days(2)), 100)},
		},
	}
	var contracts []*argusv1.ContractSnapshot
	for i, c := range cases {
		group := scenario{name: c.name, items: items(10, 20, 20, 20, 30, 99)}.contracts(int64(i+1) * 100)
		group[0].Payments = c.payments
		if c.signed {
			group[0].Contract.SignDate = stamp(signed)
		}
		contracts = append(contracts, group...)
	}
	rows := compute(t, contracts)
	if len(rows) != len(cases) {
		t.Fatalf("got %d rows, want %d", len(rows), len(cases))
	}
	for i, c := range cases {
		if got, _ := rows[i]["first_payment_within_window"].(bool); got != c.want {
			t.Errorf("%s: first_payment_within_window = %v, want %v", c.name, rows[i]["first_payment_within_window"], c.want)
		}
	}
}

// sliceParams are the thresholds PostgreSQL uses in production.
var sliceParams = map[string]float64{
	"min_group_size":           30,
	"minimum_prepayment":       50,
	"early_payment_days":       15,
	"minimum_robust_deviation": 3,
}

// TestParityOnSlice computes the indicator on the real-data slice. Compare
// the table with PostgreSQL afterwards; see src/backend/internal/argus/PORTING.md.
//
// The 2025 slice yields no rows on either side: in every group of 30 or more
// items most prepayments are equal, so the deviation is zero and nothing has
// a score. The test therefore checks the reader, not a row count.
func TestParityOnSlice(t *testing.T) {
	built := modtest.OnSlice(t, modtest.Step{Module: anomalousprepayment.Module, Params: sliceParams})
	rows := built.Rows(t, anomalousprepayment.Module.Tables[0])
	t.Logf("%d rows", len(rows))
	keys := make([][2]int64, 0, len(rows))
	for _, row := range rows {
		contract, _ := row["contract_id"].(int64)
		plan, _ := row["contract_plan_id"].(int64)
		keys = append(keys, [2]int64{contract, plan})
	}
	if len(slices.Compact(keys)) != len(rows) {
		t.Fatal("rows are not unique by contract and planned item")
	}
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
		group := scenario{name: "two", items: items(10, 20, 20, 20, 30, 99, 80)}
		return rowIDs(t, compute(t, group.contracts(100)))
	}
	first, second := build(), build()
	if len(first) != 2 {
		t.Fatalf("%d rows, want 2", len(first))
	}
	if !slices.Equal(first, second) {
		t.Errorf("identifiers changed between builds of the same facts: %v, then %v", first, second)
	}
}
