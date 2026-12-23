package partnershipintensity_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/partnershipintensity"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

var params = map[string]float64{"threshold": 0.7, "min_count": 5}

// facts collects fixture contracts and gives each a new id.
type facts struct {
	contracts []*analyticsv1.ContractSnapshot
}

// add appends count counted contracts between the customer and the supplier
// and returns them so that a test can change one rule on them.
func (f *facts) add(customer, supplier string, count int) []*analyticsv1.Contract {
	added := make([]*analyticsv1.Contract, 0, count)
	for range count {
		id := int64(len(f.contracts) + 1)
		at := timestamppb.New(time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC))
		contract := &analyticsv1.Contract{
			Id: id, RootId: id, LastUpdateDate: at, Crdate: at,
			ContractSum: 100_000, FinYear: 2025, RegionId: 1,
			RefContractYearTypeId: 1, RefContractTypeId: 1,
			CustomerBin: customer, SupplierBin: supplier, FaktTradeName: "Открытый конкурс",
		}
		f.contracts = append(f.contracts, &analyticsv1.ContractSnapshot{
			Contract: contract,
			Customer: &analyticsv1.Company{Pid: 1, Bin: customer, NameRu: "Заказчик " + customer},
			Supplier: &analyticsv1.Company{Pid: 2, Bin: supplier, NameRu: "Поставщик " + supplier},
		})
		added = append(added, contract)
	}
	return added
}

func (f *facts) build(t *testing.T) *modtest.Built {
	t.Helper()
	return modtest.Run(t, modtest.Fixtures{Contracts: f.contracts},
		modtest.Step{Module: partnershipintensity.Module, Params: params})
}

// pairs returns the reported pairs keyed "customer supplier year".
func pairs(t *testing.T, built *modtest.Built) map[string]map[string]any {
	t.Helper()
	byPair := make(map[string]map[string]any)
	for _, row := range built.Rows(t, partnershipintensity.Module.Tables[0]) {
		byPair[fmt.Sprintf("%v %v %v", row["customer_bin"], row["supplier_bin"], row["year"])] = row
	}
	return byPair
}

func wantPairs(t *testing.T, rows map[string]map[string]any, keys ...string) {
	t.Helper()
	if len(rows) != len(keys) {
		t.Errorf("want %d pairs, got %d: %v", len(keys), len(rows), rows)
	}
	for _, key := range keys {
		if _, ok := rows[key]; !ok {
			t.Errorf("no pair %q", key)
		}
	}
}

func TestPairIsReportedWhenSupplierDependsOnCustomer(t *testing.T) {
	var f facts
	f.add("C1", "S1", 7)
	f.add("C2", "S1", 3)  // the supplier's other contracts
	f.add("C1", "S9", 13) // the customer buys mostly elsewhere

	rows := pairs(t, f.build(t))
	wantPairs(t, rows, "C1 S1 2025", "C1 S9 2025")
	want := map[string]any{
		"customer_name":       "Заказчик C1",
		"supplier_name":       "Поставщик S1",
		"count":               int64(7),
		"supplier_percentage": 0.7, // exactly on the threshold
		"customer_percentage": 0.35,
		"supplier_total":      int64(10),
		"customer_total":      int64(20),
		"region_id":           int64(1),
	}
	for column, value := range want {
		if got := rows["C1 S1 2025"][column]; got != value {
			t.Errorf("%s: want %v, got %v", column, value, got)
		}
	}
}

func TestPairIsReportedWhenCustomerDependsOnSupplier(t *testing.T) {
	var f facts
	f.add("C1", "S1", 7)
	f.add("C1", "S2", 3)  // the customer's other contracts
	f.add("C9", "S1", 13) // the supplier sells mostly elsewhere

	rows := pairs(t, f.build(t))
	wantPairs(t, rows, "C1 S1 2025", "C9 S1 2025")
	if got := rows["C1 S1 2025"]["customer_percentage"]; got != 0.7 {
		t.Errorf("customer_percentage: want 0.7, got %v", got)
	}
}

func TestPairBelowShareThresholdOnBothSidesIsNotReported(t *testing.T) {
	var f facts
	f.add("C1", "S1", 69)
	f.add("C1", "S2", 31)
	f.add("C2", "S1", 31)
	f.add("C2", "S2", 69)

	wantPairs(t, pairs(t, f.build(t)))
}

func TestPairNeedsMinimumNumberOfContracts(t *testing.T) {
	var f facts
	f.add("C1", "S1", 5) // exactly the minimum
	f.add("C2", "S2", 4)

	wantPairs(t, pairs(t, f.build(t)), "C1 S1 2025")
}

func TestOnlyOriginalOneYearOrdinaryContractsFrom2016AreCounted(t *testing.T) {
	var f facts
	f.add("C1", "S1", 5)

	f.add("C2", "S2", 5)[0].RefContractYearTypeId = 2
	f.add("C3", "S3", 5)[0].RefContractTypeId = 2
	amended := f.add("C4", "S4", 5)
	amended[0].ParentId, amended[0].RootId = amended[1].Id, amended[1].Id
	for _, contract := range f.add("C5", "S5", 5) {
		contract.FinYear = 2015
	}
	f.add("C6", "S6", 5)[0].Deleted = true
	// Neither does a deleted contract dilute the shares of a pair.
	f.add("C7", "S7", 7)
	for _, contract := range append(f.add("C7", "S8", 4), f.add("C8", "S7", 4)...) {
		contract.Deleted = true
	}

	rows := pairs(t, f.build(t))
	wantPairs(t, rows, "C1 S1 2025", "C7 S7 2025")
	if got := rows["C7 S7 2025"]["customer_total"]; got != int64(7) {
		t.Errorf("customer_total: want 7, got %v", got)
	}
}

func TestSharesAreTakenWithinOneYear(t *testing.T) {
	var f facts
	f.add("C1", "S1", 7)
	// Other contracts of both companies in another year do not dilute 2025.
	for _, contract := range f.add("C1", "S2", 10) {
		contract.FinYear = 2024
	}
	for _, contract := range f.add("C2", "S1", 10) {
		contract.FinYear = 2024
	}

	rows := pairs(t, f.build(t))
	wantPairs(t, rows, "C1 S1 2025", "C1 S2 2024", "C2 S1 2024")
	if got := rows["C1 S1 2025"]["supplier_percentage"]; got != 1.0 {
		t.Errorf("supplier_percentage: want 1, got %v", got)
	}
}

func TestPairRegionIsMostFrequentRegionAndSmallestOnTie(t *testing.T) {
	var f facts
	frequent := f.add("C1", "S1", 5)
	frequent[0].RegionId, frequent[1].RegionId, frequent[2].RegionId = 7, 7, 7
	tied := f.add("C2", "S2", 6)
	for i, contract := range tied {
		contract.RegionId = []int32{9, 9, 9, 4, 4, 4}[i]
	}

	rows := pairs(t, f.build(t))
	if got := rows["C1 S1 2025"]["region_id"]; got != int64(7) {
		t.Errorf("most frequent region: want 7, got %v", got)
	}
	if got := rows["C2 S2 2025"]["region_id"]; got != int64(4) {
		t.Errorf("tied regions: want 4, got %v", got)
	}
}

func TestContractListHoldsOriginalContractsOfReportedPairs(t *testing.T) {
	var f facts
	listed := f.add("C1", "S1", 6)
	listed[0].RefContractYearTypeId = 2 // listed, not counted
	listed[1].RegionId = 3
	f.add("C2", "S2", 4) // not reported
	f.add("C1", "S1", 1)[0].Deleted = true
	amendment := f.add("C1", "S1", 1)[0]
	amendment.ParentId, amendment.RootId = listed[2].Id, listed[2].Id

	built := f.build(t)
	rows := built.Rows(t, partnershipintensity.Module.Tables[1])
	if len(rows) != 6 {
		t.Fatalf("want 6 listed contracts, got %d: %v", len(rows), rows)
	}
	for i, row := range rows {
		if row["id"] != listed[i].Id {
			t.Errorf("row %d: want contract %d, got %v", i, listed[i].Id, row["id"])
		}
		if row["counted"] != (i != 0) {
			t.Errorf("contract %v: counted is %v", row["id"], row["counted"])
		}
	}
	if got := rows[1]["region_id"]; got != int64(3) {
		t.Errorf("region of a listed contract: want its own region 3, got %v", got)
	}
	if got := pairs(t, built)["C1 S1 2025"]["count"]; got != int64(5) {
		t.Errorf("count: want 5, got %v", got)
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
		var f facts
		f.add("C1", "S1", 7)
		f.add("C2", "S1", 3)
		f.add("C1", "S9", 13)
		return rowIDs(t, f.build(t).Rows(t, partnershipintensity.Module.Tables[0]))
	}
	first, second := build(), build()
	if len(first) != 2 {
		t.Fatalf("%d rows, want 2", len(first))
	}
	if !slices.Equal(first, second) {
		t.Errorf("identifiers changed between builds of the same facts: %v, then %v", first, second)
	}
}
