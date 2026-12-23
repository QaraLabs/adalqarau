package contractsumincrease_test

import (
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/contractsumincrease"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

var params = map[string]float64{"sum_threshold": 50_000, "percentage_threshold": 15}

func at(day int) *timestamppb.Timestamp {
	return timestamppb.New(time.Date(2025, 3, day, 6, 0, 0, 0, time.UTC))
}

// contract is a one-year contract of chain root with the given sum. A parent
// of 0 makes it the original contract of its chain.
func contract(id, root, parent int64, sum float64) *analyticsv1.ContractSnapshot {
	return &analyticsv1.ContractSnapshot{
		Contract: &analyticsv1.Contract{
			Id: id, RootId: root, ParentId: parent, LastUpdateDate: at(1), Crdate: at(int(id%20) + 1),
			ContractSum: sum, FinYear: 2025, RegionId: 1, RefContractYearTypeId: 1,
			CustomerBin: "100000000001", SupplierBin: "200000000001",
			FaktTradeName: "Открытый конкурс", TrdBuyId: 9000 + id, TrdBuyNumberAnno: "ANNO",
		},
		Customer: &analyticsv1.Company{Pid: 1, Bin: "100000000001", NameRu: "Акимат"},
		Supplier: &analyticsv1.Company{Pid: 2, Bin: "200000000001", NameRu: "ТОО Ромашка"},
	}
}

// chain is an original contract of 100 000 followed by one amendment per
// given sum, each amending the previous one. Ids are base, base+1, ...
func chain(base int64, sums ...float64) []*analyticsv1.ContractSnapshot {
	contracts := []*analyticsv1.ContractSnapshot{contract(base, base, 0, 100_000)}
	for i, sum := range sums {
		id := base + int64(i) + 1
		contracts = append(contracts, contract(id, base, id-1, sum))
	}
	return contracts
}

func build(t *testing.T, chains ...[]*analyticsv1.ContractSnapshot) map[int64]map[string]any {
	t.Helper()
	var fixtures modtest.Fixtures
	for _, contracts := range chains {
		fixtures.Contracts = append(fixtures.Contracts, contracts...)
	}
	built := modtest.Run(t, fixtures, modtest.Step{Module: contractsumincrease.Module, Params: params})
	byLast := make(map[int64]map[string]any)
	for _, row := range built.Rows(t, contractsumincrease.Module.Tables[0]) {
		byLast[integer(t, row["last_id"])] = row
	}
	return byLast
}

func integer(t *testing.T, value any) int64 {
	t.Helper()
	typed, ok := value.(int64)
	if !ok {
		t.Fatalf("want an integer, got %T (%v)", value, value)
	}
	return typed
}

func wantLasts(t *testing.T, rows map[int64]map[string]any, lasts ...int64) {
	t.Helper()
	if len(rows) != len(lasts) {
		t.Errorf("want %d rows, got %d: %v", len(lasts), len(rows), rows)
	}
	for _, last := range lasts {
		if _, ok := rows[last]; !ok {
			t.Errorf("no row for final contract %d", last)
		}
	}
}

func TestIncreaseIsMeasuredFromOriginalToFinalAmendment(t *testing.T) {
	// The middle amendment is far above the threshold but is amended again.
	rows := build(t, chain(100, 500_000, 130_000))

	wantLasts(t, rows, 102)
	row := rows[102]
	want := map[string]any{
		"first_id":                  int64(100),
		"contract_sum_diff_percent": 30.0,
		"fakt_sum_diff_percent":     nil,
		"first_contract_sum":        100_000.0,
		"last_contract_sum":         130_000.0,
		"contract_count":            int64(3),
		"fakt_trade_name":           "Открытый конкурс",
		"customer_bin":              "100000000001",
		"customer_name":             "Акимат",
		"supplier_bin":              "200000000001",
		"supplier_name":             "ТОО Ромашка",
		"region_id":                 int64(1),
		"year":                      int64(2025),
		"last_contract_date":        at(3).AsTime(),
		"trd_buy_id":                int64(9100),
		"trd_buy_number_anno":       "ANNO",
	}
	for column, value := range want {
		got := row[column]
		if instant, ok := got.(time.Time); ok {
			got = instant.UTC()
		}
		if got != value {
			t.Errorf("%s: want %v, got %v", column, value, got)
		}
	}
}

func TestIncreaseThresholdIsInclusive(t *testing.T) {
	rows := build(t,
		chain(100, 115_000),    // exactly 15%
		chain(200, 114_999.99), // one tiyn short
		chain(300, 85_000),     // a decrease
	)
	wantLasts(t, rows, 101)
}

func TestOriginalContractMustReachSumThresholdBySumOrPaidSum(t *testing.T) {
	small := chain(100, 60_000)
	small[0].Contract.ContractSum = 40_000

	paid := chain(200, 60_000)
	paid[0].Contract.ContractSum = 40_000
	paid[0].Contract.FaktSum = 50_000
	paid[1].Contract.FaktSum = 75_000

	exact := chain(300, 60_000)
	exact[0].Contract.ContractSum = 50_000

	rows := build(t, small, paid, exact)
	wantLasts(t, rows, 201, 301)
	if got := rows[201]["fakt_sum_diff_percent"]; got != 50.0 {
		t.Errorf("fakt_sum_diff_percent: want 50, got %v", got)
	}
}

func TestOnlyOneYearContractsAreCompared(t *testing.T) {
	multiYearOriginal := chain(100, 200_000)
	multiYearOriginal[0].Contract.RefContractYearTypeId = 2

	multiYearFinal := chain(200, 200_000)
	multiYearFinal[1].Contract.RefContractYearTypeId = 2

	rows := build(t, multiYearOriginal, multiYearFinal, chain(300, 200_000))
	wantLasts(t, rows, 301)
}

func TestOriginalContractWithoutAmendmentsIsNotAnIncrease(t *testing.T) {
	rows := build(t, chain(100))
	wantLasts(t, rows)
}

func TestContractWithParentIsNotAnOriginal(t *testing.T) {
	// The chain's first contract in the data is itself an amendment of a
	// contract that is not there.
	orphan := chain(100, 200_000)
	orphan[0].Contract.ParentId = 7

	rows := build(t, orphan)
	wantLasts(t, rows)
}

// A deleted contract is no part of its chain: the amendment before a deleted
// one is the final one unless the chain goes on after it, and a chain with a
// deleted original has no sum to compare with.
func TestDeletedContractsAreNoPartOfTheChain(t *testing.T) {
	deletedLast := chain(100, 130_000, 900_000)
	deletedLast[2].Contract.Deleted = true
	deletedIncrease := chain(200, 130_000)
	deletedIncrease[1].Contract.Deleted = true
	deletedOriginal := chain(300, 130_000)
	deletedOriginal[0].Contract.Deleted = true
	deletedMiddle := chain(400, 120_000, 130_000, 140_000)
	deletedMiddle[2].Contract.Deleted = true

	rows := build(t, deletedLast, deletedIncrease, deletedOriginal, deletedMiddle)
	wantLasts(t, rows, 101, 403)
	if got := integer(t, rows[101]["contract_count"]); got != 2 {
		t.Errorf("contract_count of 101: want 2, got %d", got)
	}
	if got := integer(t, rows[403]["contract_count"]); got != 3 {
		t.Errorf("contract_count of 403: want 3, got %d", got)
	}
}

func TestEveryFinalAmendmentOfBranchedChainIsReported(t *testing.T) {
	branched := chain(100, 120_000)
	// A second amendment of the original contract, next to 101.
	branched = append(branched, contract(110, 100, 100, 150_000))
	// A branch that does not reach the threshold.
	branched = append(branched, contract(120, 100, 100, 105_000))

	rows := build(t, branched)
	wantLasts(t, rows, 101, 110)
	if got := integer(t, rows[110]["contract_count"]); got != 4 {
		t.Errorf("contract_count: want 4, got %d", got)
	}
}

func TestChainContractsListEveryContractOfReportedChains(t *testing.T) {
	reported := chain(100, 500_000, 130_000)
	reported[1].Contract.RefContractYearTypeId = 2 // still part of the chain
	other := chain(200, 101_000)
	other[0].Contract.RegionId = 2
	deleted := contract(150, 100, 102, 140_000)
	deleted.Contract.Deleted = true

	var fixtures modtest.Fixtures
	fixtures.Contracts = append(fixtures.Contracts, reported...)
	fixtures.Contracts = append(fixtures.Contracts, other...)
	fixtures.Contracts = append(fixtures.Contracts, deleted)
	built := modtest.Run(t, fixtures, modtest.Step{Module: contractsumincrease.Module, Params: params})

	rows := built.Rows(t, contractsumincrease.Module.Tables[1])
	if len(rows) != 3 {
		t.Fatalf("want 3 chain contracts, got %d: %v", len(rows), rows)
	}
	for i, row := range rows {
		if got := integer(t, row["contract_id"]); got != 100+int64(i) {
			t.Errorf("row %d: want contract %d, got %d", i, 100+i, got)
		}
		if got := integer(t, row["root_id"]); got != 100 {
			t.Errorf("row %d: want root 100, got %d", i, got)
		}
		if got := integer(t, row["region_id"]); got != 1 {
			t.Errorf("row %d: want the original contract's region 1, got %d", i, got)
		}
	}
	if got := integer(t, rows[2]["parent_id"]); got != 101 {
		t.Errorf("parent of 102: want 101, got %d", got)
	}
	if got := rows[2]["contract_sum"]; got != 130_000.0 {
		t.Errorf("contract_sum of 102: want 130000, got %v", got)
	}
}
