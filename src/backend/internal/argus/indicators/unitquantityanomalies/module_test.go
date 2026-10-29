package unitquantityanomalies_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/unitquantityanomalies"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
)

// created is when the fixture contracts were created: noon in Almaty.
var created = time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC)

// item is an eligible planned item of two units at the given unit price.
func item(id int64, code string, unitPrice float64, change func(*argusv1.ContractPlan)) *argusv1.ContractPlan {
	plan := &argusv1.ContractPlan{
		Id: id, RefEnstruCode: code, RefUnitsCode: "796", DescRu: "Бумага", ExtraDescRu: "А4",
		Price: unitPrice, Count: 2, Amount: 2 * unitPrice, IsActive: true,
	}
	if change != nil {
		change(plan)
	}
	return plan
}

// items are eligible planned items of one catalogue code at the unit prices,
// numbered from 1.
func items(code string, unitPrices ...float64) []*argusv1.ContractPlan {
	plans := make([]*argusv1.ContractPlan, 0, len(unitPrices))
	for i, price := range unitPrices {
		plans = append(plans, item(int64(i+1), code, price, nil))
	}
	return plans
}

// contract is a root contract of the one-year purchase type with the items.
func contract(id int64, plans ...*argusv1.ContractPlan) *argusv1.ContractSnapshot {
	return &argusv1.ContractSnapshot{
		Contract: &argusv1.Contract{
			Id: id, RootId: id, LastUpdateDate: timestamppb.New(created), Crdate: timestamppb.New(created),
			ContractSum: 100_000, FinYear: 2025, RegionId: 7,
			RefContractYearTypeId: 1, RefContractTypeId: 1,
			CustomerBin: "100000000001", SupplierBin: "200000000001",
			FaktTradeName: "Открытый конкурс", TrdBuyId: 9000 + id, TrdBuyNumberAnno: "ANNO-1",
		},
		Plans:    plans,
		Customer: &argusv1.Company{Pid: 1, Bin: "100000000001", NameRu: "Акимат"},
		Supplier: &argusv1.Company{Pid: 2, Bin: "200000000001", NameRu: "ТОО Ромашка"},
	}
}

// The fixture thresholds: groups of at least five items, prices at least 1.5
// standard deviations from the mean.
func compute(t *testing.T, contracts ...*argusv1.ContractSnapshot) *modtest.Built {
	t.Helper()
	return modtest.Run(t, modtest.Fixtures{Contracts: contracts}, modtest.Step{
		Module: unitquantityanomalies.Module,
		Params: map[string]float64{"min_group_size": 5, "zscore_threshold": 1.5},
	})
}

// anomalies lists the selected items of each catalogue code as "contract/item".
func anomalies(t *testing.T, built *modtest.Built) map[string][]string {
	t.Helper()
	selected := make(map[string][]string)
	for _, row := range built.Rows(t, unitquantityanomalies.Module.Tables[0]) {
		code, _ := row["ref_enstru_code"].(string)
		selected[code] = append(selected[code], fmt.Sprintf("%v/%v", row["contract_id"], row["contract_plan_id"]))
	}
	return selected
}

func TestSelectsPricesFarFromTheirGroup(t *testing.T) {
	// Prices 13, 8, 9, 9, 11 have mean 10 and sample standard deviation 2, so
	// 13 is exactly 1.5 deviations above the mean, in a group of exactly five.
	cases := []struct {
		name   string
		prices []float64
		want   []string
	}{
		{"on both thresholds, above the mean", []float64{13, 8, 9, 9, 11}, []string{"%d/1"}},
		{"on both thresholds, below the mean", []float64{7, 12, 11, 11, 9}, []string{"%d/1"}},
		{"just inside the threshold", []float64{12.9, 8, 9, 9, 11}, nil},
		// 30 is exactly 1.5 deviations from the mean of these four.
		{"one item short of a group", []float64{10, 10, 10, 30}, nil},
		{"the same with a fifth item", []float64{10, 10, 10, 30, 10}, []string{"%d/4"}},
		{"equal prices have no deviation", []float64{10, 10, 10, 10, 10}, nil},
	}

	contracts := make([]*argusv1.ContractSnapshot, 0, len(cases))
	for i, c := range cases {
		contracts = append(contracts, contract(int64(i+1), items(fmt.Sprintf("code-%d", i+1), c.prices...)...))
	}
	selected := anomalies(t, compute(t, contracts...))
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var want []string
			for _, pattern := range c.want {
				want = append(want, fmt.Sprintf(pattern, i+1))
			}
			if got := selected[fmt.Sprintf("code-%d", i+1)]; fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("selected %v, want %v", got, want)
			}
		})
	}
}

// Equal unit prices bought in different quantities are one price. A float
// division of each sum by its quantity lands a bit either side of it, and
// that spread must not make a group or an anomaly (production: 35 items at
// 200,892.85 in 24 quantities were all selected).
func TestEqualUnitPricesInDifferentQuantitiesHaveNoDeviation(t *testing.T) {
	plans := make([]*argusv1.ContractPlan, 0, 35)
	for i := range 35 {
		quantity := float64(i%24 + 1)
		plans = append(plans, item(int64(i+1), "code-equal", 200892.85, func(plan *argusv1.ContractPlan) {
			plan.Count = quantity
			plan.Amount = 200892.85 * quantity
		}))
	}
	if selected := anomalies(t, compute(t, contract(1, plans...)))["code-equal"]; len(selected) != 0 {
		t.Errorf("selected %d items of one price: %v", len(selected), selected)
	}
}

// Each case is the group 10, 10, 10, 30 and a fifth item priced 10. With the
// fifth item compared, 30 is an anomaly; without it the group is too small.
func TestComparesOnlyEligibleItemsOfTheSameCodeUnitAndYear(t *testing.T) {
	cases := []struct {
		name     string
		fifth    func(*argusv1.ContractPlan)
		contract func(*argusv1.Contract)
		want     bool
	}{
		{name: "an eligible item", want: true},
		{name: "a deleted item", fifth: func(p *argusv1.ContractPlan) { p.IsDeleted = true }},
		{name: "an inactive item", fifth: func(p *argusv1.ContractPlan) { p.IsActive = false }},
		{name: "an item without a quantity", fifth: func(p *argusv1.ContractPlan) { p.Count = 0 }},
		{name: "an item without a sum", fifth: func(p *argusv1.ContractPlan) { p.Amount, p.Price = 0, 0 }},
		{name: "an item with a negative amount", fifth: func(p *argusv1.ContractPlan) { p.Amount, p.Sum1 = -20, 20 }},
		{name: "an item of another unit", fifth: func(p *argusv1.ContractPlan) { p.RefUnitsCode = "166" }},
		{name: "an item priced by its alternative sum", fifth: func(p *argusv1.ContractPlan) { p.Amount, p.Sum1 = 0, 20 }, want: true},
		{name: "an item priced by price times quantity", fifth: func(p *argusv1.ContractPlan) { p.Amount = 0 }, want: true},
		{name: "an item of another financial year", contract: func(c *argusv1.Contract) { c.FinYear = 2024 }},
		{name: "an item of an amendment", contract: func(c *argusv1.Contract) { c.RootId, c.ParentId = 1, 1 }},
		{name: "an item of a root contract that names a parent", contract: func(c *argusv1.Contract) { c.ParentId = 1 }},
		{name: "an item of a contract that is not one-year", contract: func(c *argusv1.Contract) { c.RefContractYearTypeId = 2 }},
		{name: "an item of a contract that is not a purchase", contract: func(c *argusv1.Contract) { c.RefContractTypeId = 2 }},
		// The fifth item is in another region and contract: groups span them.
		{name: "an item of another region", contract: func(c *argusv1.Contract) { c.RegionId = 8 }, want: true},
	}

	var contracts []*argusv1.ContractSnapshot
	for i, c := range cases {
		code := fmt.Sprintf("code-%d", i+1)
		contracts = append(contracts, contract(int64(100+i), items(code, 10, 10, 10, 30)...))
		other := contract(int64(200+i), item(5, code, 10, c.fifth))
		if c.contract != nil {
			c.contract(other.GetContract())
		}
		contracts = append(contracts, other)
	}
	selected := anomalies(t, compute(t, contracts...))
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := selected[fmt.Sprintf("code-%d", i+1)]
			if c.want && fmt.Sprint(got) != fmt.Sprintf("[%d/4]", 100+i) {
				t.Errorf("selected %v, want the item priced 30", got)
			}
			if !c.want && got != nil {
				t.Errorf("selected %v, want nothing: the fifth item must not be compared", got)
			}
		})
	}
}

func TestIgnoresItemsWithoutCodeOrUnit(t *testing.T) {
	noCode := items("", 13, 8, 9, 9, 11)
	noUnit := items("code-1", 13, 8, 9, 9, 11)
	for _, plan := range noUnit {
		plan.RefUnitsCode = ""
	}
	built := compute(t, contract(1, noCode...), contract(2, noUnit...))
	if got := anomalies(t, built); len(got) != 0 {
		t.Errorf("selected %v, want nothing", got)
	}
	if rows := built.Rows(t, unitquantityanomalies.Module.Tables[1]); len(rows) != 0 {
		t.Errorf("%d items without a code or a unit are offered for comparison", len(rows))
	}
}

func TestDescribesTheAnomalyAndItsComparisonGroup(t *testing.T) {
	second := contract(2, items("code-1", 9, 11)...)
	second.Contract.RegionId = 8
	second.Contract.SupplierBin = "200000000002"
	second.Supplier = &argusv1.Company{Pid: 3, Bin: "200000000002", NameRu: "ТОО Лютик"}
	built := compute(t,
		contract(1, items("code-1", 13, 8, 9)...),
		second,
		// Another group: its items are not part of the comparison.
		contract(3, items("code-2", 50, 50)...),
	)

	rows := built.Rows(t, unitquantityanomalies.Module.Tables[0])
	if len(rows) != 1 {
		t.Fatalf("got %d anomalies, want 1", len(rows))
	}
	want := map[string]any{
		"contract_id": int64(1), "contract_plan_id": int64(1),
		"customer_bin": "100000000001", "customer_name": "Акимат",
		"supplier_bin": "200000000001", "supplier_name": "ТОО Ромашка",
		"year": int64(2025), "region_id": int64(7), "fakt_trade_name": "Открытый конкурс",
		"ref_enstru_code": "code-1", "ref_enstru_name": "Бумага — А4", "ref_units_code": "796",
		"quantity": 2.0, "amount": 26.0, "unit_price": 13.0,
		"group_avg_unit_price": 10.0, "group_stddev_unit_price": 2.0,
		"zscore": 1.5, "zscore_abs": 1.5, "group_size": int64(5),
		"trd_buy_id": int64(9001), "trd_buy_number_anno": "ANNO-1",
	}
	for column, value := range want {
		if rows[0][column] != value {
			t.Errorf("%s = %v, want %v", column, rows[0][column], value)
		}
	}
	if got, _ := rows[0]["contract_date"].(time.Time); !got.Equal(created) {
		t.Errorf("contract_date = %v, want %v", rows[0]["contract_date"], created)
	}

	// The comparison group is every compared item of the anomaly's code,
	// unit, and year, with the parties of each.
	var group []map[string]any
	for _, row := range built.Rows(t, unitquantityanomalies.Module.Tables[1]) {
		if row["ref_enstru_code"] == "code-1" && row["ref_units_code"] == "796" && row["year"] == int64(2025) {
			group = append(group, row)
		}
	}
	if len(group) != 5 {
		t.Fatalf("comparison group has %d items, want 5", len(group))
	}
	last := map[string]any{
		"contract_id": int64(2), "contract_plan_id": int64(2),
		"customer_bin": "100000000001", "customer_name": "Акимат",
		"supplier_bin": "200000000002", "supplier_name": "ТОО Лютик",
		"region_id": int64(8), "ref_enstru_name": "Бумага — А4",
		"quantity": 2.0, "amount": 22.0, "unit_price": 11.0,
	}
	for column, value := range last {
		if group[4][column] != value {
			t.Errorf("comparison item %s = %v, want %v", column, group[4][column], value)
		}
	}
}

// TestParityOnSlice computes the indicator on the real-data slice with
// production thresholds. Compare the tables with PostgreSQL afterwards; see
// src/backend/internal/argus/PORTING.md.
func TestParityOnSlice(t *testing.T) {
	built := modtest.OnSlice(t, modtest.Step{
		Module: unitquantityanomalies.Module,
		Params: map[string]float64{"min_group_size": 30, "zscore_threshold": 3},
	})
	if rows := built.Rows(t, unitquantityanomalies.Module.Tables[0]); len(rows) == 0 {
		t.Fatal("no rows on the slice")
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
		built := compute(t,
			contract(1, items("code-1", 13, 8, 9, 9, 11)...),
			contract(2, items("code-2", 13, 8, 9, 9, 11)...),
		)
		return rowIDs(t, built.Rows(t, unitquantityanomalies.Module.Tables[0]))
	}
	first, second := build(), build()
	if len(first) != 2 {
		t.Fatalf("%d rows, want 2", len(first))
	}
	if !slices.Equal(first, second) {
		t.Errorf("identifiers changed between builds of the same facts: %v, then %v", first, second)
	}
}
