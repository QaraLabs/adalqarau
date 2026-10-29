package paymentwithoutact_test

import (
	"math"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/paymentwithoutact"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
)

// created is when the fixture contracts were created: noon in Almaty.
var created = time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC)

// testParams trust a cell of at least 10 contracts with acts on 80% of them,
// and report contracts of at least 100 000 paid within 30 days or to 80%.
var testParams = map[string]float64{
	"min_cell_contracts":     10,
	"act_coverage_threshold": 0.8,
	"minimum_contract_sum":   100_000,
	"early_payment_days":     30,
	"paid_share_threshold":   0.8,
}

func stamp(at time.Time) *timestamppb.Timestamp { return timestamppb.New(at) }

func days(n int) time.Duration { return time.Duration(n) * 24 * time.Hour }

func payment(id int64, at time.Time, sum float64) *argusv1.Payment {
	return &argusv1.Payment{Id: id, PaySum: sum, PayDate: stamp(at)}
}

// root is a root contract of 100 000 in the given procurement method, without
// a signing date, acts, or payments.
func root(id int64, method string) *argusv1.ContractSnapshot {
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

// amendment is a later record in the chain of the given root.
func amendment(id, rootID int64, method string) *argusv1.ContractSnapshot {
	snapshot := root(id, method)
	snapshot.Contract.RootId = rootID
	snapshot.Contract.ParentId = rootID
	return snapshot
}

func withAct(snapshot *argusv1.ContractSnapshot) *argusv1.ContractSnapshot {
	snapshot.Acts = []*argusv1.Act{{Id: snapshot.GetContract().GetId(), TypeAct: 1}}
	return snapshot
}

func withDeletedAct(snapshot *argusv1.ContractSnapshot) *argusv1.ContractSnapshot {
	snapshot.Acts = []*argusv1.Act{{Id: snapshot.GetContract().GetId(), TypeAct: 1, IsDeleted: true}}
	return snapshot
}

// scenario is one cell of its own: a subject contract paid 10 000 two days
// after it was created, and other root contracts of the same method, some of
// them with an act. By default the cell sits exactly on both cell thresholds:
// 10 contracts, 8 of them with an act.
type scenario struct {
	name string
	// others and acts size the rest of the cell; zero values mean 9 and 8.
	others, acts int
	change       func(subject *argusv1.ContractSnapshot)
	// extra returns more contracts given the subject's id and method.
	extra    func(subjectID int64, method string) []*argusv1.ContractSnapshot
	selected bool
}

// contracts builds the scenario's cell. Identifiers start at base; the
// subject is base itself.
func (s scenario) contracts(base int64) []*argusv1.ContractSnapshot {
	others, acts := s.others, s.acts
	if others == 0 {
		others, acts = 9, 8
	}
	subject := root(base, s.name)
	subject.Payments = []*argusv1.Payment{payment(base, created.Add(days(2)), 10_000)}
	if s.change != nil {
		s.change(subject)
	}
	all := []*argusv1.ContractSnapshot{subject}
	for i := range others {
		other := root(base+1+int64(i), s.name)
		if i < acts {
			withAct(other)
		}
		all = append(all, other)
	}
	if s.extra != nil {
		all = append(all, s.extra(base, s.name)...)
	}
	return all
}

func paid(payments ...*argusv1.Payment) func(*argusv1.ContractSnapshot) {
	return func(s *argusv1.ContractSnapshot) { s.Payments = payments }
}

func paidAt(at time.Time, sum float64) func(*argusv1.ContractSnapshot) {
	return paid(payment(1, at, sum))
}

func compute(t *testing.T, contracts []*argusv1.ContractSnapshot) []map[string]any {
	t.Helper()
	built := modtest.Run(t, modtest.Fixtures{Contracts: contracts}, modtest.Step{
		Module: paymentwithoutact.Module,
		Params: testParams,
	})
	return built.Rows(t, paymentwithoutact.Module.Tables[0])
}

func TestSelectsPaidContractsWithoutActsInTrustedCells(t *testing.T) {
	late := created.Add(days(60))
	// Almaty moved from UTC+6 to UTC+5 on 1 March 2024, so 30 calendar days
	// from 15 February 2024 last an hour longer than 30 times 24 hours.
	signed2024 := time.Date(2024, 2, 15, 6, 0, 0, 0, time.UTC)
	signedIn2024 := func(paidAfter time.Duration) func(*argusv1.ContractSnapshot) {
		return func(s *argusv1.ContractSnapshot) {
			s.Contract.SignDate = stamp(signed2024)
			s.Payments = []*argusv1.Payment{payment(1, signed2024.Add(paidAfter), 10_000)}
		}
	}

	scenarios := []scenario{
		{name: "paid two days after creation", selected: true},
		{name: "paid at the signing instant", change: paidAt(created, 10_000), selected: true},
		{name: "paid a second before signing", change: paidAt(created.Add(-time.Second), 10_000)},
		{name: "paid exactly when the window closes", change: paidAt(created.Add(days(30)), 10_000), selected: true},
		{name: "paid a second after the window closes", change: paidAt(created.Add(days(30)+time.Second), 10_000)},
		{name: "paid late exactly to the paid share", change: paidAt(late, 80_000), selected: true},
		{name: "paid late a tiyn under the paid share", change: paidAt(late, 79_999.99)},
		{
			name:     "refund keeps the net total on the paid share",
			change:   paid(payment(1, late, 90_000), payment(2, late.Add(days(1)), -10_000)),
			selected: true,
		},
		{
			name:   "refund takes the net total under the paid share",
			change: paid(payment(1, late, 90_000), payment(2, late.Add(days(1)), -10_000.01)),
		},
		{
			name:   "payment fully refunded",
			change: paid(payment(1, created.Add(days(2)), 10_000), payment(2, created.Add(days(3)), -10_000)),
		},
		{
			name:   "only the refund falls inside the window",
			change: paid(payment(1, created.Add(days(2)), -1_000), payment(2, late, 10_000)),
		},
		{name: "never paid", change: paid()},
		{
			name:   "paid only on an amendment",
			change: paid(),
			extra: func(subjectID int64, method string) []*argusv1.ContractSnapshot {
				changed := amendment(subjectID+50, subjectID, method)
				changed.Payments = []*argusv1.Payment{payment(1, created.Add(days(2)), 90_000)}
				return []*argusv1.ContractSnapshot{changed}
			},
		},
		{
			name:   "contract sum a tiyn under the minimum",
			change: func(s *argusv1.ContractSnapshot) { s.Contract.ContractSum = 99_999.99 },
		},
		{
			// One more contract keeps the cell at ten without the subject.
			name: "deleted contract", others: 10, acts: 8,
			change: func(s *argusv1.ContractSnapshot) { s.Contract.Deleted = true },
		},
		{
			name: "amendment record", others: 10, acts: 8,
			change: func(s *argusv1.ContractSnapshot) {
				s.Contract.RootId = s.GetContract().GetId() + 1
				s.Contract.ParentId = s.GetContract().GetId() + 1
			},
		},
		{name: "act on the contract", change: func(s *argusv1.ContractSnapshot) { withAct(s) }},
		{name: "only a deleted act on the contract", change: func(s *argusv1.ContractSnapshot) { withDeletedAct(s) }, selected: true},
		{
			name: "act on an amendment of the chain",
			extra: func(subjectID int64, method string) []*argusv1.ContractSnapshot {
				return []*argusv1.ContractSnapshot{withAct(amendment(subjectID+50, subjectID, method))}
			},
		},
		{name: "cell one contract short", others: 8, acts: 8},
		{name: "cell under the act coverage", others: 9, acts: 7},
		{
			name: "deleted contract does not fill the cell", others: 8, acts: 8,
			extra: func(subjectID int64, method string) []*argusv1.ContractSnapshot {
				deleted := withAct(root(subjectID+50, method))
				deleted.Contract.Deleted = true
				return []*argusv1.ContractSnapshot{deleted}
			},
		},
		{
			name: "amendment does not fill the cell", others: 8, acts: 8,
			extra: func(subjectID int64, method string) []*argusv1.ContractSnapshot {
				return []*argusv1.ContractSnapshot{withAct(amendment(subjectID+50, subjectID+1, method))}
			},
		},
		{
			name: "deleted act does not cover the cell", others: 8, acts: 7,
			extra: func(subjectID int64, method string) []*argusv1.ContractSnapshot {
				return []*argusv1.ContractSnapshot{withDeletedAct(root(subjectID+50, method))}
			},
		},
		{
			name: "act on an amendment covers the cell", others: 9, acts: 7,
			extra: func(subjectID int64, method string) []*argusv1.ContractSnapshot {
				// The eighth other contract has no act of its own.
				return []*argusv1.ContractSnapshot{withAct(amendment(subjectID+50, subjectID+8, method))}
			},
			selected: true,
		},
		{
			name: "window counts from the signing date",
			change: func(s *argusv1.ContractSnapshot) {
				s.Contract.SignDate = stamp(created.Add(days(10)))
				s.Payments = []*argusv1.Payment{payment(1, created.Add(days(35)), 10_000)}
			},
			selected: true,
		},
		{
			name: "creation date is ignored once signed",
			change: func(s *argusv1.ContractSnapshot) {
				s.Contract.SignDate = stamp(created.Add(-days(40)))
			},
		},
		{name: "window is 30 calendar days in Almaty", change: signedIn2024(days(30) + time.Hour), selected: true},
		{name: "window closes after 30 calendar days in Almaty", change: signedIn2024(days(30) + time.Hour + time.Second)},
	}

	var contracts []*argusv1.ContractSnapshot
	want := make(map[int64]string)
	names := make(map[int64]string)
	for i, s := range scenarios {
		base := int64(i+1) * 100
		contracts = append(contracts, s.contracts(base)...)
		names[base] = s.name
		if s.selected {
			want[base] = s.name
		}
	}

	got := make(map[int64]bool)
	for _, row := range compute(t, contracts) {
		id, _ := row["contract_id"].(int64)
		got[id] = true
		if _, ok := want[id]; !ok {
			t.Errorf("contract %d selected (%s), want it left out", id, names[id])
		}
	}
	for id, name := range want {
		if !got[id] {
			t.Errorf("contract %d not selected (%s)", id, name)
		}
	}
}

func TestRowCarriesEvidenceAndDimensions(t *testing.T) {
	s := scenario{
		name: "Открытый конкурс",
		change: func(s *argusv1.ContractSnapshot) {
			s.Contract.SignDate = stamp(created.Add(days(1)))
			s.Payments = []*argusv1.Payment{
				payment(1, created.Add(days(4)), 40_000),
				payment(2, created.Add(days(2)+12*time.Hour), 25_000),
				payment(3, created.Add(days(1)), -5_000),
			}
		},
	}
	rows := compute(t, s.contracts(100))
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	row := rows[0]

	wantValues := map[string]any{
		"contract_id":                 int64(100),
		"customer_bin":                "100000000001",
		"customer_name":               "Акимат",
		"supplier_bin":                "200000000001",
		"supplier_name":               "ТОО Ромашка",
		"year":                        int64(2025),
		"region_id":                   int64(7),
		"fakt_trade_name":             "Открытый конкурс",
		"contract_sum":                100_000.0,
		"paid_sum":                    60_000.0,
		"paid_share":                  0.6,
		"first_payment_days":          1.5,
		"act_coverage":                0.8,
		"coverage_contract_count":     int64(10),
		"coverage_act_contract_count": int64(8),
		"trd_buy_id":                  int64(9100),
		"trd_buy_number_anno":         "ANNO-1",
		"ref_enstru_code":             "",
	}
	for column, want := range wantValues {
		if number, isNumber := want.(float64); isNumber {
			if got, _ := row[column].(float64); math.Abs(got-number) > 1e-12 {
				t.Errorf("%s = %v, want %v", column, row[column], want)
			}
			continue
		}
		if row[column] != want {
			t.Errorf("%s = %v, want %v", column, row[column], want)
		}
	}
	wantTimes := map[string]time.Time{
		"first_payment_date": created.Add(days(2) + 12*time.Hour),
		"contract_date":      created,
	}
	for column, want := range wantTimes {
		if got, _ := row[column].(time.Time); !got.Equal(want) {
			t.Errorf("%s = %v, want %v", column, row[column], want)
		}
	}
}

func TestSubjectIsNamedOnlyWhenPlannedItemsAgree(t *testing.T) {
	plan := func(id int64, code, unit, description string) *argusv1.ContractPlan {
		return &argusv1.ContractPlan{Id: id, RefEnstruCode: code, RefUnitsCode: unit, DescRu: description, IsActive: true}
	}
	planned := func(plans ...*argusv1.ContractPlan) func(*argusv1.ContractSnapshot) {
		return func(s *argusv1.ContractSnapshot) { s.Plans = plans }
	}
	inactive := plan(3, "999", "796", "Прочее")
	inactive.IsActive = false
	deleted := plan(4, "998", "796", "Прочее")
	deleted.IsDeleted = true
	fallback := plan(1, "171", "796", "")
	fallback.ExtraDescRu = "Бумага офисная"

	cases := []struct {
		name             string
		plans            []*argusv1.ContractPlan
		code, unit, text string
	}{
		{name: "one item", plans: []*argusv1.ContractPlan{plan(1, "171", "796", "Бумага")}, code: "171", unit: "796", text: "Бумага"},
		{
			name:  "items of one code and unit",
			plans: []*argusv1.ContractPlan{plan(1, " 171 ", "796", "Бумага Б"), plan(2, "171", "796", "Бумага А")},
			code:  "171", unit: "796", text: "Бумага А",
		},
		{name: "two codes", plans: []*argusv1.ContractPlan{plan(1, "171", "796", "Бумага"), plan(2, "172", "796", "Картон")}},
		{name: "two units", plans: []*argusv1.ContractPlan{plan(1, "171", "796", "Бумага"), plan(2, "171", "166", "Бумага")}},
		{
			name:  "inactive, deleted, and uncoded items are ignored",
			plans: []*argusv1.ContractPlan{plan(1, "171", "796", "Бумага"), inactive, deleted, plan(5, "  ", "166", "Без кода")},
			code:  "171", unit: "796", text: "Бумага",
		},
		{name: "extra description stands in for a missing one", plans: []*argusv1.ContractPlan{fallback}, code: "171", unit: "796", text: "Бумага офисная"},
		{name: "no items"},
	}

	var contracts []*argusv1.ContractSnapshot
	for i, c := range cases {
		contracts = append(contracts, scenario{name: c.name, change: planned(c.plans...)}.contracts(int64(i+1)*100)...)
	}
	rows := compute(t, contracts)
	if len(rows) != len(cases) {
		t.Fatalf("got %d rows, want %d", len(rows), len(cases))
	}
	for i, c := range cases {
		row := rows[i]
		if row["ref_enstru_code"] != c.code || row["ref_units_code"] != c.unit || row["ref_enstru_name"] != c.text {
			t.Errorf("%s: subject = (%v, %v, %v), want (%q, %q, %q)", c.name,
				row["ref_enstru_code"], row["ref_units_code"], row["ref_enstru_name"], c.code, c.unit, c.text)
		}
	}
}

// TestParityOnSlice computes the indicator on the real-data slice with the
// thresholds PostgreSQL uses in production. Compare the table with PostgreSQL
// afterwards; see src/backend/internal/argus/PORTING.md.
func TestParityOnSlice(t *testing.T) {
	built := modtest.OnSlice(t, modtest.Step{
		Module: paymentwithoutact.Module,
		Params: map[string]float64{
			"min_cell_contracts":     30,
			"act_coverage_threshold": 0.80,
			"minimum_contract_sum":   10_000_000,
			"early_payment_days":     30,
			"paid_share_threshold":   0.80,
		},
	})
	if rows := built.Rows(t, paymentwithoutact.Module.Tables[0]); len(rows) == 0 {
		t.Fatal("no rows on the slice")
	}
}
