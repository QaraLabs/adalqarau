package duplicateplancosts_test

import (
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/duplicateplancosts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
)

// created is when the fixture contracts were created: noon in Almaty.
var created = time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC)

// item is an eligible planned item: 10 units at 100 each, 1000 in total.
func item(id int64, change func(*argusv1.ContractPlan)) *argusv1.ContractPlan {
	plan := &argusv1.ContractPlan{
		Id: id, RefEnstruCode: "172312.700.000001", RefUnitsCode: "796",
		DescRu: "Бумага", ExtraDescRu: "А4 белая",
		Price: 100, Count: 10, Amount: 1000, IsActive: true,
	}
	if change != nil {
		change(plan)
	}
	return plan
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

func compute(t *testing.T, contracts ...*argusv1.ContractSnapshot) *modtest.Built {
	t.Helper()
	return modtest.Run(t, modtest.Fixtures{Contracts: contracts}, modtest.Step{
		Module: duplicateplancosts.Module,
		Params: map[string]float64{"min_duplicate_count": 2},
	})
}

func TestSelectsItemsRepeatedInOneContract(t *testing.T) {
	// pair is the base item twice, the second copy changed.
	pair := func(change func(*argusv1.ContractPlan)) []*argusv1.ContractPlan {
		return []*argusv1.ContractPlan{item(1, nil), item(2, change)}
	}
	alter := func(snapshot *argusv1.ContractSnapshot, apply func(*argusv1.Contract)) *argusv1.ContractSnapshot {
		apply(snapshot.GetContract())
		return snapshot
	}
	cases := []struct {
		name     string
		contract func(id int64) *argusv1.ContractSnapshot
		want     bool
	}{
		{"two identical items", func(id int64) *argusv1.ContractSnapshot { return contract(id, pair(nil)...) }, true},
		{"a single item", func(id int64) *argusv1.ContractSnapshot { return contract(id, item(1, nil)) }, false},
		{"another catalogue code", func(id int64) *argusv1.ContractSnapshot {
			return contract(id, pair(func(p *argusv1.ContractPlan) { p.RefEnstruCode = "172312.700.000002" })...)
		}, false},
		{"another unit", func(id int64) *argusv1.ContractSnapshot {
			return contract(id, pair(func(p *argusv1.ContractPlan) { p.RefUnitsCode = "166" })...)
		}, false},
		{"another description", func(id int64) *argusv1.ContractSnapshot {
			return contract(id, pair(func(p *argusv1.ContractPlan) { p.ExtraDescRu = "А3 белая" })...)
		}, false},
		{"description differing in case and spacing only", func(id int64) *argusv1.ContractSnapshot {
			return contract(id, pair(func(p *argusv1.ContractPlan) { p.DescRu, p.ExtraDescRu = " бумага\t", "а4 \n БЕЛАЯ " })...)
		}, true},
		{"another price", func(id int64) *argusv1.ContractSnapshot {
			return contract(id, pair(func(p *argusv1.ContractPlan) { p.Price = 100.01 })...)
		}, false},
		{"quantity differing in the sixth decimal place", func(id int64) *argusv1.ContractSnapshot {
			return contract(id, pair(func(p *argusv1.ContractPlan) { p.Count = 10.000001 })...)
		}, false},
		{"quantity differing beyond the sixth decimal place", func(id int64) *argusv1.ContractSnapshot {
			return contract(id, pair(func(p *argusv1.ContractPlan) { p.Count = 10.0000001 })...)
		}, true},
		{"another sum", func(id int64) *argusv1.ContractSnapshot {
			return contract(id, pair(func(p *argusv1.ContractPlan) { p.Amount = 1000.01 })...)
		}, false},
		{"one copy deleted", func(id int64) *argusv1.ContractSnapshot {
			return contract(id, pair(func(p *argusv1.ContractPlan) { p.IsDeleted = true })...)
		}, false},
		{"one copy inactive", func(id int64) *argusv1.ContractSnapshot {
			return contract(id, pair(func(p *argusv1.ContractPlan) { p.IsActive = false })...)
		}, false},
		{"no catalogue code", func(id int64) *argusv1.ContractSnapshot {
			blank := func(p *argusv1.ContractPlan) { p.RefEnstruCode = "" }
			return contract(id, item(1, blank), item(2, blank))
		}, false},
		{"no unit", func(id int64) *argusv1.ContractSnapshot {
			blank := func(p *argusv1.ContractPlan) { p.RefUnitsCode = "" }
			return contract(id, item(1, blank), item(2, blank))
		}, true},
		{"no sum at all", func(id int64) *argusv1.ContractSnapshot {
			blank := func(p *argusv1.ContractPlan) { p.Amount, p.Price = 0, 0 }
			return contract(id, item(1, blank), item(2, blank))
		}, false},
		{"a negative amount is not replaced by the alternative sum", func(id int64) *argusv1.ContractSnapshot {
			negative := func(p *argusv1.ContractPlan) { p.Amount, p.Sum1 = -1000, 1000 }
			return contract(id, item(1, negative), item(2, negative))
		}, false},
		{"the same item in two contracts", func(id int64) *argusv1.ContractSnapshot { return contract(id, item(1, nil)) }, false},
		{"the same item in two contracts, other contract", func(id int64) *argusv1.ContractSnapshot { return contract(id, item(1, nil)) }, false},
		{"an amendment, not a root contract", func(id int64) *argusv1.ContractSnapshot {
			return alter(contract(id, pair(nil)...), func(c *argusv1.Contract) { c.RootId, c.ParentId = 1, 1 })
		}, false},
		{"a root contract that names a parent", func(id int64) *argusv1.ContractSnapshot {
			return alter(contract(id, pair(nil)...), func(c *argusv1.Contract) { c.ParentId = 1 })
		}, false},
		{"not a one-year contract", func(id int64) *argusv1.ContractSnapshot {
			return alter(contract(id, pair(nil)...), func(c *argusv1.Contract) { c.RefContractYearTypeId = 2 })
		}, false},
		{"not a purchase contract", func(id int64) *argusv1.ContractSnapshot {
			return alter(contract(id, pair(nil)...), func(c *argusv1.Contract) { c.RefContractTypeId = 2 })
		}, false},
	}

	contracts := make([]*argusv1.ContractSnapshot, 0, len(cases))
	for i, c := range cases {
		contracts = append(contracts, c.contract(int64(i+1)))
	}
	selected := make(map[int64]bool)
	for _, row := range compute(t, contracts...).Rows(t, duplicateplancosts.Module.Tables[0]) {
		id, _ := row["contract_id"].(int64)
		selected[id] = true
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := selected[int64(i+1)]; got != c.want {
				t.Errorf("selected = %v, want %v", got, c.want)
			}
		})
	}
}

func TestTakesTheSumFromTheFirstSourceThatHasOne(t *testing.T) {
	alternative := func(p *argusv1.ContractPlan) { p.Amount, p.Sum1 = 0, 500 }
	computed := func(p *argusv1.ContractPlan) { p.Amount, p.Sum1, p.Price, p.Count = 0, 0, 10.5, 2.5 }
	rows := compute(t,
		contract(1, item(1, alternative), item(2, alternative)),
		contract(2, item(1, computed), item(2, computed)),
	).Rows(t, duplicateplancosts.Module.Tables[0])
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if rows[0]["duplicate_sum"] != 1000.0 || rows[0]["duplicate_price"] != 500.0 {
		t.Errorf("alternative sum: %v, want 2 x 500", rows[0])
	}
	if rows[1]["duplicate_sum"] != 52.5 || rows[1]["duplicate_price"] != 26.25 {
		t.Errorf("price times quantity: %v, want 2 x 26.25", rows[1])
	}
}

func TestDescribesEachGroupAndItsItems(t *testing.T) {
	other := func(p *argusv1.ContractPlan) {
		p.RefEnstruCode, p.DescRu, p.ExtraDescRu = "262011.000.000001", "Ноутбук", ""
	}
	built := compute(t, contract(5,
		item(11, nil), item(12, other), item(13, nil), item(14, other),
		item(15, func(p *argusv1.ContractPlan) { p.DescRu = "бумага" }),
		item(16, func(p *argusv1.ContractPlan) { p.Amount = 7 }),
	))

	rows := built.Rows(t, duplicateplancosts.Module.Tables[0])
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want one per group of repeated items", len(rows))
	}
	want := map[string]any{
		"contract_id": int64(5), "group_plan_id": int64(11),
		"customer_bin": "100000000001", "customer_name": "Акимат",
		"supplier_bin": "200000000001", "supplier_name": "ТОО Ромашка",
		"year": int64(2025), "region_id": int64(7), "fakt_trade_name": "Открытый конкурс",
		"ref_enstru_code": "172312.700.000001", "ref_units_code": "796",
		// Of the names in the group, the greatest: lower case sorts last.
		"ref_enstru_name": "бумага — А4 белая",
		"duplicate_sum":   3000.0, "duplicate_count": int64(3), "contract_count": int64(1), "duplicate_price": 1000.0,
		"contract_date": created, "trd_buy_id": int64(9005), "trd_buy_number_anno": "ANNO-1",
	}
	for column, value := range want {
		if at, isTime := value.(time.Time); isTime {
			if got, _ := rows[0][column].(time.Time); !got.Equal(at) {
				t.Errorf("%s = %v, want %v", column, rows[0][column], at)
			}
			continue
		}
		if rows[0][column] != value {
			t.Errorf("%s = %v, want %v", column, rows[0][column], value)
		}
	}
	if got, _ := rows[0]["contract_plan_ids"].([]int64); !slices.Equal(got, []int64{11, 13, 15}) {
		t.Errorf("contract_plan_ids = %v, want [11 13 15]", rows[0]["contract_plan_ids"])
	}
	if rows[1]["group_plan_id"] != int64(12) || rows[1]["ref_enstru_name"] != "Ноутбук" || rows[1]["duplicate_count"] != int64(2) {
		t.Errorf("second group = %v, want items 12 and 14 named Ноутбук", rows[1])
	}

	items := built.Rows(t, duplicateplancosts.Module.Tables[1])
	if len(items) != 5 {
		t.Fatalf("got %d evidence items, want 5", len(items))
	}
	first := map[string]any{
		"contract_id": int64(5), "group_plan_id": int64(11), "contract_plan_id": int64(11), "region_id": int64(7),
		"ref_enstru_code": "172312.700.000001", "ref_enstru_name": "Бумага — А4 белая", "ref_units_code": "796",
		"normalized_description": "бумага а4 белая", "plan_price": 100.0, "plan_quantity": 10.0, "plan_sum": 1000.0,
	}
	for column, value := range first {
		if items[0][column] != value {
			t.Errorf("evidence %s = %v, want %v", column, items[0][column], value)
		}
	}
	var grouped []int64
	for _, row := range items {
		group, _ := row["group_plan_id"].(int64)
		plan, _ := row["contract_plan_id"].(int64)
		grouped = append(grouped, group, plan)
	}
	if !slices.Equal(grouped, []int64{11, 11, 11, 13, 11, 15, 12, 12, 12, 14}) {
		t.Errorf("evidence (group, item) pairs = %v", grouped)
	}
}

// TestParityOnSlice computes the indicator on the real-data slice with the
// production threshold. Compare the tables with PostgreSQL afterwards; see
// src/backend/internal/argus/PORTING.md.
func TestParityOnSlice(t *testing.T) {
	built := modtest.OnSlice(t, modtest.Step{
		Module: duplicateplancosts.Module,
		Params: map[string]float64{"min_duplicate_count": 2},
	})
	if rows := built.Rows(t, duplicateplancosts.Module.Tables[0]); len(rows) == 0 {
		t.Fatal("no rows on the slice")
	}
	if rows := built.Rows(t, duplicateplancosts.Module.Tables[1]); len(rows) == 0 {
		t.Fatal("no evidence rows on the slice")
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
		other := func(p *argusv1.ContractPlan) { p.RefEnstruCode = "172312.700.000002" }
		built := compute(t,
			// Two groups in one contract and a group with the same first item
			// in another contract.
			contract(1, item(1, nil), item(2, nil), item(3, other), item(4, other)),
			contract(2, item(1, nil), item(2, nil)),
		)
		return rowIDs(t, built.Rows(t, duplicateplancosts.Module.Tables[0]))
	}
	first, second := build(), build()
	if len(first) != 3 {
		t.Fatalf("%d rows, want 3", len(first))
	}
	if !slices.Equal(first, second) {
		t.Errorf("identifiers changed between builds of the same facts: %v, then %v", first, second)
	}
}
