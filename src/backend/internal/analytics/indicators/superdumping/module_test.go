package superdumping_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/superdumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

var signed = timestamppb.New(time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC))

// contract is a root contract of 100 000 with one planned item, which the
// indicator selects when planned is at least 125 000 at a 20% threshold.
func contract(id int64, planned float64, change func(*analyticsv1.ContractSnapshot)) *analyticsv1.ContractSnapshot {
	snapshot := &analyticsv1.ContractSnapshot{
		Contract: &analyticsv1.Contract{
			Id: id, RootId: id, LastUpdateDate: signed, Crdate: signed,
			ContractSum: 100_000, FinYear: 2025, RegionId: 7,
			CustomerBin: "100000000001", SupplierBin: "200000000001",
			FaktTradeName: "Открытый конкурс", TrdBuyId: 9000 + id, TrdBuyNumberAnno: "ANNO-1",
		},
		Plans:    []*analyticsv1.ContractPlan{{Id: id * 10, Amount: planned, IsActive: true}},
		Customer: &analyticsv1.Company{Pid: 1, Bin: "100000000001", NameRu: "Акимат"},
		Supplier: &analyticsv1.Company{Pid: 2, Bin: "200000000001", NameRu: "ТОО Ромашка"},
	}
	if change != nil {
		change(snapshot)
	}
	return snapshot
}

func compute(t *testing.T, percentage float64, contracts ...*analyticsv1.ContractSnapshot) []map[string]any {
	t.Helper()
	built := modtest.Run(t, modtest.Fixtures{Contracts: contracts}, modtest.Step{
		Module: superdumping.Module,
		Params: map[string]float64{"sum_threshold": 50_000, "percentage_threshold": percentage},
	})
	return built.Rows(t, superdumping.Module.Tables[0])
}

func ids(rows []map[string]any) []int64 {
	found := make([]int64, 0, len(rows))
	for _, row := range rows {
		id, _ := row["id"].(int64)
		found = append(found, id)
	}
	return found
}

func TestSelectsOnlyEligibleContractsAtOrPastTheThreshold(t *testing.T) {
	cases := []struct {
		name     string
		planned  float64
		change   func(*analyticsv1.ContractSnapshot)
		selected bool
	}{
		{name: "discount past the threshold", planned: 200_000, selected: true},
		{name: "discount exactly at the threshold", planned: 125_000, selected: true},
		{
			name: "discount one tiyn under the threshold", planned: 100_000,
			change: func(s *analyticsv1.ContractSnapshot) { s.Contract.ContractSum = 80_000.01 },
		},
		{name: "discount under the threshold", planned: 110_000},
		{name: "no discount", planned: 100_000},
		{name: "signed above the plan", planned: 90_000},
		{
			// Unlike minimal dumping, the method is not part of the definition.
			name: "direct award", planned: 200_000, selected: true,
			change: func(s *analyticsv1.ContractSnapshot) {
				s.Contract.FaktTradeName = "Из одного источника путем прямого заключения договора"
			},
		},
		{
			name: "unknown method", planned: 200_000, selected: true,
			change: func(s *analyticsv1.ContractSnapshot) { s.Contract.FaktTradeName = "" },
		},
		{
			name: "amendment", planned: 200_000,
			change: func(s *analyticsv1.ContractSnapshot) { s.Contract.RootId, s.Contract.ParentId = 1, 1 },
		},
		{
			name: "root with a parent", planned: 200_000,
			change: func(s *analyticsv1.ContractSnapshot) { s.Contract.ParentId = 1 },
		},
		{
			name: "deleted", planned: 200_000,
			change: func(s *analyticsv1.ContractSnapshot) { s.Contract.Deleted = true },
		},
		{
			name: "both sums below the sum threshold", planned: 80_000,
			change: func(s *analyticsv1.ContractSnapshot) { s.Contract.ContractSum, s.Contract.FaktSum = 40_000, 49_999.99 },
		},
		{
			name: "contract sum exactly at the sum threshold", planned: 100_000, selected: true,
			change: func(s *analyticsv1.ContractSnapshot) { s.Contract.ContractSum = 50_000 },
		},
		{
			name: "actual sum exactly at the sum threshold", planned: 80_000, selected: true,
			change: func(s *analyticsv1.ContractSnapshot) { s.Contract.ContractSum, s.Contract.FaktSum = 40_000, 50_000 },
		},
		{
			name: "no planned items", planned: 200_000,
			change: func(s *analyticsv1.ContractSnapshot) { s.Plans = nil },
		},
		{
			name: "planned item deleted", planned: 200_000,
			change: func(s *analyticsv1.ContractSnapshot) { s.Plans[0].IsDeleted = true },
		},
		{
			name: "planned item inactive", planned: 200_000,
			change: func(s *analyticsv1.ContractSnapshot) { s.Plans[0].IsActive = false },
		},
		{
			name: "planned items summed", planned: 60_000, selected: true,
			change: func(s *analyticsv1.ContractSnapshot) {
				s.Plans = append(s.Plans, &analyticsv1.ContractPlan{Id: s.Plans[0].Id + 1, Amount: 70_000, IsActive: true})
			},
		},
		{
			// Only the active 60 000 + 40 000 count, which is no discount at all.
			name: "deleted and inactive items do not raise the plan", planned: 60_000,
			change: func(s *analyticsv1.ContractSnapshot) {
				id := s.Plans[0].Id
				s.Plans = append(s.Plans,
					&analyticsv1.ContractPlan{Id: id + 1, Amount: 40_000, IsActive: true},
					&analyticsv1.ContractPlan{Id: id + 2, Amount: 50_000, IsActive: true, IsDeleted: true},
					&analyticsv1.ContractPlan{Id: id + 3, Amount: 50_000},
				)
			},
		},
		{
			name: "a negative item does not lower the plan", planned: 130_000, selected: true,
			change: func(s *analyticsv1.ContractSnapshot) {
				s.Plans = append(s.Plans, &analyticsv1.ContractPlan{Id: s.Plans[0].Id + 1, Amount: -50_000, IsActive: true})
			},
		},
	}

	var (
		contracts []*analyticsv1.ContractSnapshot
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

	got := ids(compute(t, 20, contracts...))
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

func TestThresholdComesFromTheParameter(t *testing.T) {
	rows := compute(t, 30, contract(1, 125_000, nil), contract(2, 150_000, nil))
	if got := ids(rows); !slices.Equal(got, []int64{2}) {
		t.Fatalf("selected %v, want only the 33%% discount", got)
	}
}

// A contract without a sum has no discount to measure, whatever its actual sum.
func TestSkipsContractsWithoutASum(t *testing.T) {
	rows := compute(t, 20, contract(1, 200_000, func(s *analyticsv1.ContractSnapshot) {
		s.Contract.ContractSum, s.Contract.FaktSum = 0, 100_000
	}))
	if len(rows) != 0 {
		t.Fatalf("selected %v", ids(rows))
	}
}

func TestRowCarriesEvidenceAndReadDimensions(t *testing.T) {
	rows := compute(t, 20, contract(1, 200_000, nil))
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	row := rows[0]

	percentage, _ := row["dumping_percentage"].(float64)
	if want := 50.0; math.Abs(percentage-want) > 1e-9 {
		t.Errorf("dumping_percentage = %v, want %v", percentage, want)
	}
	contractDate, _ := row["contract_date"].(time.Time)
	if !contractDate.Equal(signed.AsTime()) {
		t.Errorf("contract_date = %v, want %v", row["contract_date"], signed.AsTime())
	}
	want := map[string]any{
		"id":                  int64(1),
		"total_planned_sum":   200_000.0,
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
