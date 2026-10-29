package acceleratedpayments_test

import (
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/acceleratedpayments"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
)

// created is when the fixture contract was created: noon in Almaty.
var created = time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC)

func stamp(at time.Time) *timestamppb.Timestamp { return timestamppb.New(at) }

func days(n int) time.Duration { return time.Duration(n) * 24 * time.Hour }

func payment(id int64, at time.Time, sum float64) *argusv1.Payment {
	return &argusv1.Payment{Id: id, PaySum: sum, PayDate: stamp(at)}
}

// contract is an eligible contract of 100 000 without a signing date, paid
// 30 000 two days after it was created.
func contract(id int64, change func(*argusv1.ContractSnapshot)) *argusv1.ContractSnapshot {
	snapshot := &argusv1.ContractSnapshot{
		Contract: &argusv1.Contract{
			Id: id, RootId: id, LastUpdateDate: stamp(created), Crdate: stamp(created),
			ContractNumberSys: "N-1", ContractSum: 100_000, FinYear: 2025, RegionId: 7,
			RefContractStatusId: 390, RefContractYearTypeId: 1, RefContractTypeId: 1, RefSubjectTypeId: 3,
			CustomerBin: "100000000001", SupplierBin: "200000000001",
			FaktTradeName: "Открытый конкурс", TrdBuyId: 9000 + id, TrdBuyNumberAnno: "ANNO-1",
		},
		Payments: []*argusv1.Payment{payment(1, created.Add(days(2)), 30_000)},
		Customer: &argusv1.Company{Pid: 1, Bin: "100000000001", NameRu: "Акимат"},
		Supplier: &argusv1.Company{Pid: 2, Bin: "200000000001", NameRu: "ТОО Ромашка"},
	}
	if change != nil {
		change(snapshot)
	}
	return snapshot
}

// paidAt replaces the contract's payments with one of 30 000 at the instant.
func paidAt(at time.Time) func(*argusv1.ContractSnapshot) {
	return func(s *argusv1.ContractSnapshot) { s.Payments = []*argusv1.Payment{payment(1, at, 30_000)} }
}

func compute(t *testing.T, contracts ...*argusv1.ContractSnapshot) []map[string]any {
	t.Helper()
	built := modtest.Run(t, modtest.Fixtures{Contracts: contracts}, modtest.Step{
		Module: acceleratedpayments.Module,
		Params: map[string]float64{"sum_threshold": 50_000, "payment_days": 5},
	})
	return built.Rows(t, acceleratedpayments.Module.Tables[0])
}

func one(t *testing.T, snapshot *argusv1.ContractSnapshot) map[string]any {
	t.Helper()
	rows := compute(t, snapshot)
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	return rows[0]
}

func wantTime(t *testing.T, row map[string]any, column string, want time.Time) {
	t.Helper()
	got, _ := row[column].(time.Time)
	if !got.Equal(want) {
		t.Errorf("%s = %v, want %v", column, row[column], want)
	}
}

func TestSelectsOnlyEligibleContractsPaidInsideTheWindow(t *testing.T) {
	cases := []struct {
		name     string
		change   func(*argusv1.ContractSnapshot)
		selected bool
	}{
		{name: "paid two days after creation", selected: true},
		{name: "paid at the reference instant", change: paidAt(created), selected: true},
		{name: "paid a second before the reference instant", change: paidAt(created.Add(-time.Second))},
		{name: "paid a second before the window closes", change: paidAt(created.Add(days(5) - time.Second)), selected: true},
		{name: "paid exactly when the window closes", change: paidAt(created.Add(days(5)))},
		{name: "never paid", change: func(s *argusv1.ContractSnapshot) { s.Payments = nil }},
		{
			name: "only a refund inside the window",
			change: func(s *argusv1.ContractSnapshot) {
				s.Payments = []*argusv1.Payment{payment(1, created.Add(days(2)), -30_000)}
			},
		},
		{
			name:   "paid before a later signing date",
			change: func(s *argusv1.ContractSnapshot) { s.Contract.SignDate = stamp(created.Add(days(3))) },
		},
		{
			name:   "paid after an earlier signing date whose window has closed",
			change: func(s *argusv1.ContractSnapshot) { s.Contract.SignDate = stamp(created.Add(-days(4))) },
		},
		{
			name:   "no reference date",
			change: func(s *argusv1.ContractSnapshot) { s.Contract.Crdate = nil },
		},
		{
			name:   "not concluded",
			change: func(s *argusv1.ContractSnapshot) { s.Contract.RefContractStatusId = 190 },
		},
		{
			name:   "deleted",
			change: func(s *argusv1.ContractSnapshot) { s.Contract.Deleted = true },
		},
		{
			name:   "multi-year",
			change: func(s *argusv1.ContractSnapshot) { s.Contract.RefContractYearTypeId = 2 },
		},
		{
			name:   "another contract type",
			change: func(s *argusv1.ContractSnapshot) { s.Contract.RefContractTypeId = 2 },
		},
		{
			name:   "another subject type",
			change: func(s *argusv1.ContractSnapshot) { s.Contract.RefSubjectTypeId = 1 },
		},
		{
			name: "customer subject type", selected: true,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.RefSubjectTypeId = 2 },
		},
		{
			name:   "both sums below the sum threshold",
			change: func(s *argusv1.ContractSnapshot) { s.Contract.ContractSum, s.Contract.FaktSum = 49_999.99, 49_999.99 },
		},
		{
			name: "contract sum exactly at the sum threshold", selected: true,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.ContractSum = 50_000 },
		},
		{
			name: "actual sum exactly at the sum threshold", selected: true,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.ContractSum, s.Contract.FaktSum = 0, 50_000 },
		},
		{
			name: "amendment", selected: true,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.RootId, s.Contract.ParentId = 1, 1 },
		},
	}

	var (
		contracts []*argusv1.ContractSnapshot
		want      []int64
	)
	names := make(map[int64]string, len(cases))
	for i, tc := range cases {
		id := int64(100 + i)
		contracts = append(contracts, contract(id, tc.change))
		names[id] = tc.name
		if tc.selected {
			want = append(want, id)
		}
	}

	var got []int64
	for _, row := range compute(t, contracts...) {
		id, _ := row["id"].(int64)
		got = append(got, id)
	}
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

func TestSigningDateIsTheReferenceWhenPresent(t *testing.T) {
	signed := created.Add(days(10))
	row := one(t, contract(1, func(s *argusv1.ContractSnapshot) {
		s.Contract.SignDate = stamp(signed)
		s.Payments = []*argusv1.Payment{payment(1, signed.Add(days(1)), 30_000)}
	}))
	wantTime(t, row, "reference_date", signed)
	wantTime(t, row, "contract_date", created)
	wantTime(t, row, "pay_date", signed.Add(days(1)))
}

func TestReportsTheEarliestPositivePaymentInsideTheWindow(t *testing.T) {
	row := one(t, contract(1, func(s *argusv1.ContractSnapshot) {
		s.Payments = []*argusv1.Payment{
			payment(1, created.Add(days(4)), 40_000),
			payment(2, created.Add(-days(1)), 10_000),
			payment(3, created.Add(days(1)), -5_000),
			payment(4, created.Add(days(2)), 20_000),
			payment(5, created.Add(days(3)), 70_000),
		}
	}))
	wantTime(t, row, "pay_date", created.Add(days(2)))
	if row["pay_sum"] != 20_000.0 {
		t.Errorf("pay_sum = %v, want 20000", row["pay_sum"])
	}
}

// Payments made at the same instant have no order of their own; the row must
// not depend on the order they were sent in.
func TestLargestPaymentWinsAmongSimultaneousOnes(t *testing.T) {
	at := created.Add(days(2))
	for _, sums := range [][]float64{{10_000, 25_000, 15_000}, {25_000, 15_000, 10_000}} {
		row := one(t, contract(1, func(s *argusv1.ContractSnapshot) {
			s.Payments = nil
			for i, sum := range sums {
				s.Payments = append(s.Payments, payment(int64(i+1), at, sum))
			}
		}))
		if row["pay_sum"] != 25_000.0 {
			t.Errorf("payments %v: pay_sum = %v, want 25000", sums, row["pay_sum"])
		}
	}
}

// Almaty moved from UTC+6 to UTC+5 on 1 March 2024, so five calendar days
// from noon on 28 February end at noon on 4 March, 121 hours later.
func TestWindowIsCountedInAlmatyCalendarDays(t *testing.T) {
	noon := time.Date(2024, 2, 28, 6, 0, 0, 0, time.UTC)
	rows := compute(t,
		contract(1, func(s *argusv1.ContractSnapshot) {
			s.Contract.Crdate = stamp(noon)
			s.Payments = []*argusv1.Payment{payment(1, noon.Add(121*time.Hour-time.Second), 30_000)}
		}),
		contract(2, func(s *argusv1.ContractSnapshot) {
			s.Contract.Crdate = stamp(noon)
			s.Payments = []*argusv1.Payment{payment(1, noon.Add(121*time.Hour), 30_000)}
		}),
	)
	if len(rows) != 1 || rows[0]["id"] != int64(1) {
		t.Fatalf("selected %d rows, want only contract 1", len(rows))
	}
}

func TestListsTypesOfActsThatAreNotDeleted(t *testing.T) {
	rows := compute(t,
		contract(1, func(s *argusv1.ContractSnapshot) {
			s.Acts = []*argusv1.Act{
				{Id: 1, TypeAct: 2},
				{Id: 2, TypeAct: 1},
				{Id: 3, TypeAct: 1},
				{Id: 4, TypeAct: 3, IsDeleted: true},
				{Id: 5},
			}
		}),
		contract(2, nil),
	)
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if got, _ := rows[0]["act_types"].([]int64); !slices.Equal(got, []int64{1, 1, 2}) {
		t.Errorf("act_types = %v, want [1 1 2]", rows[0]["act_types"])
	}
	if got, _ := rows[1]["act_types"].([]int64); len(got) != 0 {
		t.Errorf("act_types of a contract without acts = %v, want none", rows[1]["act_types"])
	}
}

func TestRowCarriesEvidenceAndReadDimensions(t *testing.T) {
	row := one(t, contract(1, nil))
	wantTime(t, row, "reference_date", created)
	wantTime(t, row, "contract_date", created)
	wantTime(t, row, "pay_date", created.Add(days(2)))
	want := map[string]any{
		"id":                  int64(1),
		"contract_number_sys": "N-1",
		"pay_sum":             30_000.0,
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
		Module: acceleratedpayments.Module,
		Params: map[string]float64{"sum_threshold": 10_000_000, "payment_days": 5},
	})
	if rows := built.Rows(t, acceleratedpayments.Module.Tables[0]); len(rows) == 0 {
		t.Fatal("no rows on the slice")
	}
}
