package contractfragmentation_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/contractfragmentation"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	directAward = "Из одного источника путем прямого заключения договора"
	supplierBIN = "200000000001"
)

var (
	groups    = contractfragmentation.Module.Tables[0]
	contracts = contractfragmentation.Module.Tables[1]
	payments  = contractfragmentation.Module.Tables[2]
)

// thresholds admit contracts between 1 000 and 3 000 000 and group payments
// by calendar quarter.
var thresholds = map[string]float64{"min_sum": 1_000, "max_sum": 3_000_000, "month_range": 3}

// utc is an instant on a day of 2025. Before 19:00 UTC it is the same day in
// Almaty.
func utc(month time.Month, day, hour int) time.Time {
	return time.Date(2025, month, day, hour, 0, 0, 0, time.UTC)
}

func stamp(at time.Time) *timestamppb.Timestamp { return timestamppb.New(at) }

func payment(id int64, at time.Time, sum float64) *analyticsv1.Payment {
	return &analyticsv1.Payment{Id: id, PaySum: sum, PayDate: stamp(at)}
}

func customerBIN(n int) string { return fmt.Sprintf("1%011d", n) }

// contract is an eligible direct award of 1 000 000 created on 10 February
// 2025 by customer n, with one planned item of TRU code A and one payment of
// 500 on 15 February.
func contract(id int64, n int) *analyticsv1.ContractSnapshot {
	return &analyticsv1.ContractSnapshot{
		Contract: &analyticsv1.Contract{
			Id: id, RootId: id, LastUpdateDate: stamp(utc(2, 10, 7)), Crdate: stamp(utc(2, 10, 7)),
			ContractNumberSys: fmt.Sprintf("N-%d", id), ContractSum: 1_000_000, FinYear: 2025, RegionId: 7,
			RefContractYearTypeId: 1, RefContractTypeId: 1,
			CustomerBin: customerBIN(n), SupplierBin: supplierBIN,
			FaktTradeName: directAward, TrdBuyId: 9000 + id, TrdBuyNumberAnno: fmt.Sprintf("ANNO-%d", id),
		},
		Plans:    []*analyticsv1.ContractPlan{{Id: 1, RefEnstruCode: "A", IsActive: true, Amount: 100, DescRu: "Бумага"}},
		Payments: []*analyticsv1.Payment{payment(1, utc(2, 15, 7), 500)},
		Customer: &analyticsv1.Company{Pid: int64(n), Bin: customerBIN(n), NameRu: "Акимат", FullNameRu: "ГУ Акимат"},
		Supplier: &analyticsv1.Company{Pid: 1_000_000, Bin: supplierBIN, NameRu: "ТОО Ромашка", FullNameRu: "Товарищество Ромашка"},
	}
}

// pair is two contracts of customer n that form one group. change alters the
// second one.
func pair(n int, change func(*analyticsv1.ContractSnapshot)) []*analyticsv1.ContractSnapshot {
	first, second := contract(int64(n)*10+1, n), contract(int64(n)*10+2, n)
	if change != nil {
		change(second)
	}
	return []*analyticsv1.ContractSnapshot{first, second}
}

func compute(t *testing.T, params map[string]float64, snapshots ...*analyticsv1.ContractSnapshot) *modtest.Built {
	t.Helper()
	return modtest.Run(t, modtest.Fixtures{Contracts: snapshots}, modtest.Step{
		Module: contractfragmentation.Module,
		Params: params,
	})
}

func wantNumber(t *testing.T, row map[string]any, column string, want float64) {
	t.Helper()
	got, ok := row[column].(float64)
	if !ok || math.Abs(got-want) > 1e-9 {
		t.Errorf("%s = %v, want %v", column, row[column], want)
	}
}

func wantValue(t *testing.T, row map[string]any, column string, want any) {
	t.Helper()
	if row[column] != want {
		t.Errorf("%s = %v (%T), want %v", column, row[column], row[column], want)
	}
}

func wantIntegers(t *testing.T, row map[string]any, column string, want ...int64) {
	t.Helper()
	got, _ := row[column].([]int64)
	if !slices.Equal(got, want) {
		t.Errorf("%s = %v, want %v", column, row[column], want)
	}
}

func rowsOf(t *testing.T, built *modtest.Built, table module.Table, want int) []map[string]any {
	t.Helper()
	rows := built.Rows(t, table)
	if len(rows) != want {
		t.Fatalf("%s has %d rows, want %d: %v", table.Name, len(rows), want, rows)
	}
	return rows
}

func TestGroupsOnlyEligibleContractsOfOneCustomerSupplierCodeAndBlock(t *testing.T) {
	contractOf := func(change func(*analyticsv1.Contract)) func(*analyticsv1.ContractSnapshot) {
		return func(s *analyticsv1.ContractSnapshot) { change(s.GetContract()) }
	}
	planOf := func(change func(*analyticsv1.ContractPlan)) func(*analyticsv1.ContractSnapshot) {
		return func(s *analyticsv1.ContractSnapshot) { change(s.GetPlans()[0]) }
	}
	// Each case changes the second contract of a pair that otherwise forms a
	// group, so a missing group is caused by that change alone.
	cases := []struct {
		name    string
		change  func(*analyticsv1.ContractSnapshot)
		grouped bool
	}{
		{"two eligible contracts", nil, true},
		{"amendment", contractOf(func(c *analyticsv1.Contract) { c.RootId = 1 }), false},
		{"has a parent", contractOf(func(c *analyticsv1.Contract) { c.ParentId = 1 }), false},
		{"multi-year contract", contractOf(func(c *analyticsv1.Contract) { c.RefContractYearTypeId = 2 }), false},
		{"other contract type", contractOf(func(c *analyticsv1.Contract) { c.RefContractTypeId = 2 }), false},
		{"sum exactly at the maximum", contractOf(func(c *analyticsv1.Contract) { c.ContractSum = 3_000_000 }), true},
		{"sum exactly at the minimum", contractOf(func(c *analyticsv1.Contract) { c.ContractSum = 1_000 }), true},
		{"sum above the maximum", contractOf(func(c *analyticsv1.Contract) { c.ContractSum = 3_000_000.01 }), false},
		{"sum below the minimum", contractOf(func(c *analyticsv1.Contract) { c.ContractSum = 999.99 }), false},
		{"actual sum inside the range", contractOf(func(c *analyticsv1.Contract) {
			c.ContractSum, c.FaktSum = 5_000_000, 3_000_000
		}), true},
		{"actual sum above the maximum too", contractOf(func(c *analyticsv1.Contract) {
			c.ContractSum, c.FaktSum = 5_000_000, 3_000_000.01
		}), false},
		{"direct award outside public procurement", contractOf(func(c *analyticsv1.Contract) {
			c.FaktTradeName = directAward + " (не ГЗ)"
		}), false},
		{"competitive method", contractOf(func(c *analyticsv1.Contract) { c.FaktTradeName = "Открытый конкурс" }), false},
		{"other supplier", contractOf(func(c *analyticsv1.Contract) { c.SupplierBin = "200000000002" }), false},
		{"other region", contractOf(func(c *analyticsv1.Contract) { c.RegionId = 8 }), false},
		{"created in another year", contractOf(func(c *analyticsv1.Contract) {
			c.Crdate = stamp(time.Date(2024, 2, 10, 7, 0, 0, 0, time.UTC))
		}), false},
		{"no creation date", contractOf(func(c *analyticsv1.Contract) { c.Crdate = nil }), false},
		{"other TRU code", planOf(func(p *analyticsv1.ContractPlan) { p.RefEnstruCode = "B" }), false},
		{"blank TRU code", planOf(func(p *analyticsv1.ContractPlan) { p.RefEnstruCode = "  " }), false},
		{"planned item without an amount", planOf(func(p *analyticsv1.ContractPlan) { p.Amount = 0 }), false},
		{"negative planned amount", planOf(func(p *analyticsv1.ContractPlan) { p.Amount, p.Sum1 = -100, 100 }), false},
		{"planned amount from sum1", planOf(func(p *analyticsv1.ContractPlan) { p.Amount, p.Sum1 = 0, 100 }), true},
		{"planned amount from price and quantity", planOf(func(p *analyticsv1.ContractPlan) {
			p.Amount, p.Price, p.Count = 0, 20, 5
		}), true},
		{"deleted planned item", planOf(func(p *analyticsv1.ContractPlan) { p.IsDeleted = true }), false},
		{"inactive planned item", planOf(func(p *analyticsv1.ContractPlan) { p.IsActive = false }), false},
		{"deleted contract", contractOf(func(c *analyticsv1.Contract) { c.Deleted = true }), false},
		{"paid in the next block", func(s *analyticsv1.ContractSnapshot) {
			s.Payments = []*analyticsv1.Payment{payment(1, utc(4, 1, 7), 500)}
		}, false},
		{"paid in another month of the block", func(s *analyticsv1.ContractSnapshot) {
			s.Payments = []*analyticsv1.Payment{payment(1, utc(3, 31, 7), 500)}
		}, true},
		{"only a refund", func(s *analyticsv1.ContractSnapshot) {
			s.Payments = []*analyticsv1.Payment{payment(1, utc(2, 15, 7), -500)}
		}, false},
		{"no payments", func(s *analyticsv1.ContractSnapshot) { s.Payments = nil }, false},
	}

	var snapshots []*analyticsv1.ContractSnapshot
	for i, c := range cases {
		snapshots = append(snapshots, pair(i+1, c.change)...)
	}
	built := compute(t, thresholds, snapshots...)

	grouped := make(map[string]bool)
	for _, row := range built.Rows(t, groups) {
		customer, _ := row["customer_bin"].(string)
		if grouped[customer] {
			t.Errorf("customer %s has more than one group", customer)
		}
		grouped[customer] = true
		wantValue(t, row, "contract_count", int64(2))
	}
	for i, c := range cases {
		if grouped[customerBIN(i+1)] != c.grouped {
			t.Errorf("%s: grouped = %v, want %v", c.name, grouped[customerBIN(i+1)], c.grouped)
		}
	}
}

// The lower limit is 0 by default, and a sum the source does not have is stored
// as 0: such a sum must not bring a contract under the upper limit.
func TestASumTheSourceDoesNotHaveIsNotUnderTheLimit(t *testing.T) {
	cases := []struct {
		name           string
		signed, actual float64
		grouped        bool
	}{
		{"signed below the limit, no actual sum", 1_000_000, 0, true},
		{"signed above the limit, no actual sum", 10_000_000, 0, false},
		{"signed above the limit, actual below it", 10_000_000, 2_000_000, true},
		{"signed below the limit, actual above it", 1_000_000, 10_000_000, true},
		{"no signed sum, actual below the limit", 0, 2_000_000, true},
		{"no signed sum, actual above the limit", 0, 10_000_000, false},
		{"neither sum", 0, 0, false},
	}
	var snapshots []*analyticsv1.ContractSnapshot
	for i, c := range cases {
		snapshots = append(snapshots, pair(i+1, func(s *analyticsv1.ContractSnapshot) {
			s.Contract.ContractSum, s.Contract.FaktSum = c.signed, c.actual
		})...)
	}
	built := compute(t, map[string]float64{"min_sum": 0, "max_sum": 3_000_000, "month_range": 3}, snapshots...)

	grouped := make(map[any]bool)
	for _, row := range built.Rows(t, groups) {
		grouped[row["customer_bin"]] = true
	}
	for i, c := range cases {
		if grouped[customerBIN(i+1)] != c.grouped {
			t.Errorf("%s: grouped = %v, want %v", c.name, grouped[customerBIN(i+1)], c.grouped)
		}
	}
}

func TestEveryDirectAwardMethodIsEligible(t *testing.T) {
	methods := []string{
		directAward,
		directAward + " (не ГЗ)",
		directAward + " по питанию обучающихся",
	}
	var snapshots []*analyticsv1.ContractSnapshot
	for i, method := range methods {
		for _, snapshot := range pair(i+1, nil) {
			snapshot.Contract.FaktTradeName = method
			snapshots = append(snapshots, snapshot)
		}
	}
	rows := rowsOf(t, compute(t, thresholds, snapshots...), groups, len(methods))
	for i, row := range rows {
		if got, _ := row["fakt_trade_name"].(string); !slices.Contains(methods, got) {
			t.Errorf("row %d: unexpected method %q", i, got)
		}
	}
}

// Contract 11 plans 300 for code A and 100 for code B, so three quarters of
// each of its payments belong to A. Contract 12 plans only A. Code B is
// bought through one contract and forms no group.
func TestProratesPaymentsByPlannedShareAndKeepsTheEvidence(t *testing.T) {
	first, second := contract(11, 1), contract(12, 1)
	first.Plans = []*analyticsv1.ContractPlan{
		{Id: 1, RefEnstruCode: "A", IsActive: true, Amount: 100, DescRu: " Бумага ", ExtraDescRu: "А4"},
		{Id: 2, RefEnstruCode: "A", IsActive: true, Amount: 200, DescRu: "Бумага офисная"},
		{Id: 3, RefEnstruCode: "B", IsActive: true, Sum1: 100, DescRu: "Ручки"},
		// Withdrawn items take no part of the payment and give no name.
		{Id: 5, RefEnstruCode: "B", IsActive: true, IsDeleted: true, Amount: 700, DescRu: "Ручки шариковые синие"},
		{Id: 6, RefEnstruCode: "A", Amount: 700, DescRu: "Бумага офисная отозванная"},
	}
	first.Payments = []*analyticsv1.Payment{
		payment(1, utc(1, 10, 5), 1_000),
		payment(2, utc(1, 10, 9), 200),
		payment(3, utc(3, 5, 7), 400),
	}
	second.Plans = []*analyticsv1.ContractPlan{{Id: 1, RefEnstruCode: "A", IsActive: true, Amount: 50, ExtraDescRu: "Бумага"}}
	second.Payments = []*analyticsv1.Payment{payment(1, utc(2, 20, 7), 100)}
	second.Contract.TrdBuyId, second.Contract.TrdBuyNumberAnno = 0, ""
	built := compute(t, thresholds, first, second)

	group := rowsOf(t, built, groups, 1)[0]
	id, _ := group["id"].(int64)
	if id <= 0 {
		t.Errorf("id = %v, want a positive identifier", group["id"])
	}
	wantValue(t, group, "customer_bin", customerBIN(1))
	wantValue(t, group, "customer_name", "Акимат")
	wantValue(t, group, "customer_full_name", "ГУ Акимат")
	wantValue(t, group, "supplier_bin", supplierBIN)
	wantValue(t, group, "supplier_name", "ТОО Ромашка")
	wantValue(t, group, "supplier_full_name", "Товарищество Ромашка")
	wantValue(t, group, "ref_enstru_code", "A")
	// The longest description of the code, trimmed.
	wantValue(t, group, "ref_enstru_name", "Бумага офисная")
	wantValue(t, group, "ref_enstru_desc", "Бумага офисная")
	wantValue(t, group, "ref_enstru_extra_desc", "")
	wantValue(t, group, "fakt_trade_name", directAward)
	wantValue(t, group, "region_id", int64(7))
	wantValue(t, group, "year", int64(2025))
	wantValue(t, group, "month_start", int64(1))
	wantValue(t, group, "month_end", int64(3))
	wantIntegers(t, group, "block_months", 1, 2, 3)
	wantNumber(t, group, "total_sum", 1_300)
	wantNumber(t, group, "avg_month_sum", 1_300.0/3)
	wantValue(t, group, "months_count", int64(3))
	wantValue(t, group, "contract_count", int64(2))
	wantNumber(t, group, "month_sum_01", 900)
	wantNumber(t, group, "month_sum_02", 100)
	wantNumber(t, group, "month_sum_03", 300)
	wantValue(t, group, "month_sum_04", nil)
	wantIntegers(t, group, "contract_ids", 11, 12)
	// A contract without a tender contributes no tender identifiers.
	wantIntegers(t, group, "trd_buy_ids", 9011)
	if got, _ := group["trd_buy_numbers_anno"].([]string); !slices.Equal(got, []string{"ANNO-11"}) {
		t.Errorf("trd_buy_numbers_anno = %v", group["trd_buy_numbers_anno"])
	}

	members := rowsOf(t, built, contracts, 2)
	wantValue(t, members[0], "group_id", id)
	wantValue(t, members[0], "contract_id", int64(11))
	wantValue(t, members[0], "region_id", int64(7))
	wantValue(t, members[0], "contract_number_sys", "N-11")
	wantValue(t, members[0], "contract_date", "2025-02-10")
	wantNumber(t, members[0], "contract_sum", 1_000_000)
	wantNumber(t, members[0], "fakt_sum", 0)
	wantNumber(t, members[0], "pay_sum", 1_200)
	wantValue(t, members[0], "pay_date", "2025-03-05")
	wantValue(t, members[0], "trd_buy_id", int64(9011))
	wantValue(t, members[0], "trd_buy_number_anno", "ANNO-11")
	wantValue(t, members[1], "contract_id", int64(12))
	wantNumber(t, members[1], "pay_sum", 100)
	wantValue(t, members[1], "pay_date", "2025-02-20")

	// Two payments of one day are one row.
	days := rowsOf(t, built, payments, 3)
	for i, want := range []struct {
		contract int64
		day      string
		sum      float64
	}{{11, "2025-01-10", 900}, {11, "2025-03-05", 300}, {12, "2025-02-20", 100}} {
		wantValue(t, days[i], "group_id", id)
		wantValue(t, days[i], "contract_id", want.contract)
		wantValue(t, days[i], "region_id", int64(7))
		wantValue(t, days[i], "pay_date", want.day)
		wantNumber(t, days[i], "pay_sum", want.sum)
	}
}

func TestAShareThatDoesNotTerminateKeepsItsPrecision(t *testing.T) {
	snapshots := pair(1, nil)
	for _, snapshot := range snapshots {
		snapshot.Plans = []*analyticsv1.ContractPlan{
			{Id: 1, RefEnstruCode: "A", IsActive: true, Amount: 1},
			{Id: 2, RefEnstruCode: "B", IsActive: true, Amount: 2},
		}
		snapshot.Payments = []*analyticsv1.Payment{payment(1, utc(2, 15, 7), 100)}
	}
	rows := rowsOf(t, compute(t, thresholds, snapshots...), groups, 2)
	wants := map[string]float64{"A": 200.0 / 3, "B": 400.0 / 3}
	for _, row := range rows {
		code, _ := row["ref_enstru_code"].(string)
		wantNumber(t, row, "total_sum", wants[code])
		wantValue(t, row, "ref_enstru_name", "")
	}
}

// 19:30 UTC on 31 March is 00:30 on 1 April in Almaty, and 20:00 UTC on 31
// December 2024 is 1 January 2025 there.
func TestMonthsAndYearsAreAlmatyCalendarUnits(t *testing.T) {
	snapshots := pair(1, nil)
	for _, snapshot := range snapshots {
		snapshot.Contract.Crdate = stamp(time.Date(2024, 12, 31, 20, 0, 0, 0, time.UTC))
		snapshot.Payments = []*analyticsv1.Payment{payment(1, time.Date(2025, 3, 31, 19, 30, 0, 0, time.UTC), 500)}
	}
	built := compute(t, thresholds, snapshots...)

	group := rowsOf(t, built, groups, 1)[0]
	wantValue(t, group, "year", int64(2025))
	wantValue(t, group, "month_start", int64(4))
	wantValue(t, group, "month_end", int64(6))
	wantValue(t, group, "month_sum_03", nil)
	wantNumber(t, group, "month_sum_04", 1_000)

	member := rowsOf(t, built, contracts, 2)[0]
	wantValue(t, member, "contract_date", "2025-01-01")
	wantValue(t, member, "pay_date", "2025-04-01")
	wantValue(t, rowsOf(t, built, payments, 2)[0], "pay_date", "2025-04-01")
}

// With blocks of five months the year splits into 1–5, 6–10, and a last
// block that stops at December.
func TestTheLastBlockOfTheYearEndsInDecember(t *testing.T) {
	snapshots := pair(1, nil)
	for _, snapshot := range snapshots {
		snapshot.Payments = []*analyticsv1.Payment{
			payment(1, utc(10, 31, 7), 100),
			payment(2, utc(11, 1, 7), 200),
			payment(3, utc(12, 31, 7), 300),
		}
	}
	params := map[string]float64{"min_sum": 1_000, "max_sum": 3_000_000, "month_range": 5}
	rows := rowsOf(t, compute(t, params, snapshots...), groups, 2)
	slices.SortFunc(rows, func(a, b map[string]any) int {
		x, _ := a["month_start"].(int64)
		y, _ := b["month_start"].(int64)
		return int(x - y)
	})

	wantValue(t, rows[0], "month_start", int64(6))
	wantValue(t, rows[0], "month_end", int64(10))
	wantNumber(t, rows[0], "total_sum", 200)
	wantValue(t, rows[1], "month_start", int64(11))
	wantValue(t, rows[1], "month_end", int64(12))
	wantIntegers(t, rows[1], "block_months", 11, 12)
	wantNumber(t, rows[1], "total_sum", 1_000)
	wantNumber(t, rows[1], "avg_month_sum", 500)
	wantValue(t, rows[1], "months_count", int64(2))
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
		built := compute(t, thresholds, append(pair(1, nil), pair(2, nil)...)...)
		return rowIDs(t, built.Rows(t, groups))
	}
	first, second := build(), build()
	if len(first) != 2 {
		t.Fatalf("%d rows, want 2", len(first))
	}
	if !slices.Equal(first, second) {
		t.Errorf("identifiers changed between builds of the same facts: %v, then %v", first, second)
	}
}
