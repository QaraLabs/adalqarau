package minimaldumping_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/minimaldumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
)

var signed = timestamppb.New(time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC))

// contract is a competitive root contract of 100 000 with one planned item,
// which the indicator selects when planned is slightly above 100 000.
func contract(id int64, planned float64, change func(*argusv1.ContractSnapshot)) *argusv1.ContractSnapshot {
	snapshot := &argusv1.ContractSnapshot{
		Contract: &argusv1.Contract{
			Id: id, RootId: id, LastUpdateDate: signed, Crdate: signed,
			ContractSum: 100_000, FinYear: 2025, RegionId: 7,
			CustomerBin: "100000000001", SupplierBin: "200000000001",
			FaktTradeName: "Открытый конкурс", TrdBuyId: 9000 + id, TrdBuyNumberAnno: "ANNO-1",
		},
		Plans:    []*argusv1.ContractPlan{{Id: id * 10, Amount: planned, IsActive: true}},
		Customer: &argusv1.Company{Pid: 1, Bin: "100000000001", NameRu: "Акимат"},
		Supplier: &argusv1.Company{Pid: 2, Bin: "200000000001", NameRu: "ТОО Ромашка"},
	}
	if change != nil {
		change(snapshot)
	}
	return snapshot
}

func compute(t *testing.T, percentage float64, contracts ...*argusv1.ContractSnapshot) []map[string]any {
	t.Helper()
	built := modtest.Run(t, modtest.Fixtures{Contracts: contracts}, modtest.Step{
		Module: minimaldumping.Module,
		Params: map[string]float64{"sum_threshold": 50_000, "percentage_threshold": percentage},
	})
	return built.Rows(t, minimaldumping.Module.Tables[0])
}

func ids(rows []map[string]any) []int64 {
	found := make([]int64, 0, len(rows))
	for _, row := range rows {
		id, _ := row["id"].(int64)
		found = append(found, id)
	}
	return found
}

func TestSelectsOnlyEligibleContractsInsideTheBand(t *testing.T) {
	cases := []struct {
		name     string
		planned  float64
		change   func(*argusv1.ContractSnapshot)
		selected bool
	}{
		{name: "discount inside the band", planned: 102_000, selected: true},
		{name: "smallest possible discount", planned: 100_000.01, selected: true},
		{name: "no discount", planned: 100_000},
		{name: "signed above the plan", planned: 99_000},
		{
			name: "discount exactly at the threshold", planned: 100_000,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.ContractSum = 95_000 },
		},
		{
			name: "discount one tiyn under the threshold", planned: 100_000, selected: true,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.ContractSum = 95_000.01 },
		},
		{name: "discount above the threshold", planned: 110_000},
		{
			name: "direct award", planned: 102_000,
			change: func(s *argusv1.ContractSnapshot) {
				s.Contract.FaktTradeName = "Из одного источника путем прямого заключения договора"
			},
		},
		{
			name: "unknown method", planned: 102_000,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.FaktTradeName = "" },
		},
		{
			name: "another competitive method", planned: 102_000, selected: true,
			change: func(s *argusv1.ContractSnapshot) {
				s.Contract.FaktTradeName = "Запрос ценовых предложений"
			},
		},
		{
			name: "amendment", planned: 102_000,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.RootId, s.Contract.ParentId = 1, 1 },
		},
		{
			name: "root with a parent", planned: 102_000,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.ParentId = 1 },
		},
		{
			name: "deleted", planned: 102_000,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.Deleted = true },
		},
		{
			name: "both sums below the sum threshold", planned: 40_500,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.ContractSum, s.Contract.FaktSum = 40_000, 49_999.99 },
		},
		{
			name: "contract sum exactly at the sum threshold", planned: 51_000, selected: true,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.ContractSum = 50_000 },
		},
		{
			name: "actual sum exactly at the sum threshold", planned: 40_500, selected: true,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.ContractSum, s.Contract.FaktSum = 40_000, 50_000 },
		},
		{
			name: "no planned items", planned: 102_000,
			change: func(s *argusv1.ContractSnapshot) { s.Plans = nil },
		},
		{
			name: "planned item deleted", planned: 102_000,
			change: func(s *argusv1.ContractSnapshot) { s.Plans[0].IsDeleted = true },
		},
		{
			name: "planned item inactive", planned: 102_000,
			change: func(s *argusv1.ContractSnapshot) { s.Plans[0].IsActive = false },
		},
		{
			// Only the active 60 000 + 42 000 count; with the others the
			// discount would leave the band.
			name: "planned items summed without deleted, inactive, and negative ones", planned: 60_000, selected: true,
			change: func(s *argusv1.ContractSnapshot) {
				id := s.Plans[0].Id
				s.Plans = append(s.Plans,
					&argusv1.ContractPlan{Id: id + 1, Amount: 42_000, IsActive: true},
					&argusv1.ContractPlan{Id: id + 2, Amount: 50_000, IsActive: true, IsDeleted: true},
					&argusv1.ContractPlan{Id: id + 3, Amount: 50_000},
					&argusv1.ContractPlan{Id: id + 4, Amount: -50_000, IsActive: true},
				)
			},
		},
	}

	var (
		contracts []*argusv1.ContractSnapshot
		want      []int64
	)
	names := make(map[int64]string, len(cases))
	for i, tc := range cases {
		id := int64(100 + i)
		contracts = append(contracts, contract(id, tc.planned, tc.change))
		names[id] = tc.name
		if tc.selected {
			want = append(want, id)
		}
	}

	got := ids(compute(t, 5, contracts...))
	for _, id := range want {
		if !slices.Contains(got, id) {
			t.Errorf("%s: not selected", names[id])
		}
	}
	for _, id := range got {
		if !slices.Contains(want, id) {
			t.Errorf("%s: selected", names[id])
		}
	}
}

// A contract without a sum has no discount to measure, whatever its actual
// sum and however wide the band.
func TestSkipsContractsWithoutASum(t *testing.T) {
	rows := compute(t, 101, contract(1, 102_000, func(s *argusv1.ContractSnapshot) {
		s.Contract.ContractSum, s.Contract.FaktSum = 0, 100_000
	}))
	if len(rows) != 0 {
		t.Fatalf("selected %v", ids(rows))
	}
}

func TestRowCarriesEvidenceAndReadDimensions(t *testing.T) {
	rows := compute(t, 5, contract(1, 102_000, nil))
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	row := rows[0]

	percentage, _ := row["dumping_percentage"].(float64)
	if want := 2000.0 * 100 / 102_000; math.Abs(percentage-want) > 1e-9 {
		t.Errorf("dumping_percentage = %v, want %v", percentage, want)
	}
	contractDate, _ := row["contract_date"].(time.Time)
	if !contractDate.Equal(signed.AsTime()) {
		t.Errorf("contract_date = %v, want %v", row["contract_date"], signed.AsTime())
	}
	want := map[string]any{
		"id":                  int64(1),
		"total_planned_sum":   102_000.0,
		"total_contract_sum":  100_000.0,
		"fakt_trade_name":     "Открытый конкурс",
		"customer_bin":        "100000000001",
		"customer_name":       "Акимат",
		"supplier_bin":        "200000000001",
		"supplier_name":       "ТОО Ромашка",
		"region_id":           int64(7),
		"year":                int64(2025),
		"trd_buy_id":          int64(9001),
		"trd_buy_number_anno": "ANNO-1",
	}
	for column, value := range want {
		if row[column] != value {
			t.Errorf("%s = %v, want %v", column, row[column], value)
		}
	}
}

// TestParityOnSlice computes the indicator on the real-data slice with
// production thresholds. Compare the table with PostgreSQL afterwards; see
// src/backend/internal/argus/PORTING.md.
func TestParityOnSlice(t *testing.T) {
	built := modtest.OnSlice(t, modtest.Step{
		Module: minimaldumping.Module,
		Params: map[string]float64{"sum_threshold": 10_000_000, "percentage_threshold": 5},
	})
	if rows := built.Rows(t, minimaldumping.Module.Tables[0]); len(rows) == 0 {
		t.Fatal("no rows on the slice")
	}
}
