package paymentwithoutact_test

import (
	"math"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/paymentwithoutact"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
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

func payment(id int64, at time.Time, sum float64) *analyticsv1.Payment {
	return &analyticsv1.Payment{Id: id, PaySum: sum, PayDate: stamp(at)}
}

// root is a root contract of 100 000 in the given procurement method, without
// a signing date, acts, or payments.
func root(id int64, method string) *analyticsv1.ContractSnapshot {
	return &analyticsv1.ContractSnapshot{
		Contract: &analyticsv1.Contract{
			Id: id, RootId: id, LastUpdateDate: stamp(created), Crdate: stamp(created),
			ContractSum: 100_000, FinYear: 2025, RegionId: 7,
			CustomerBin: "100000000001", SupplierBin: "200000000001",
			FaktTradeName: method, TrdBuyId: 9000 + id, TrdBuyNumberAnno: "ANNO-1",
		},
		Customer: &analyticsv1.Company{Pid: 1, Bin: "100000000001", NameRu: "Акимат"},
		Supplier: &analyticsv1.Company{Pid: 2, Bin: "200000000001", NameRu: "ТОО Ромашка"},
	}
}

// amendment is a later record in the chain of the given root.
func amendment(id, rootID int64, method string) *analyticsv1.ContractSnapshot {
	snapshot := root(id, method)
	snapshot.Contract.RootId = rootID
	snapshot.Contract.ParentId = rootID
	return snapshot
}

func withAct(snapshot *analyticsv1.ContractSnapshot) *analyticsv1.ContractSnapshot {
	snapshot.Acts = []*analyticsv1.Act{{Id: snapshot.GetContract().GetId(), TypeAct: 1}}
	return snapshot
}

func withDeletedAct(snapshot *analyticsv1.ContractSnapshot) *analyticsv1.ContractSnapshot {
	snapshot.Acts = []*analyticsv1.Act{{Id: snapshot.GetContract().GetId(), TypeAct: 1, IsDeleted: true}}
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
	change       func(subject *analyticsv1.ContractSnapshot)
	// extra returns more contracts given the subject's id and method.
	extra    func(subjectID int64, method string) []*analyticsv1.ContractSnapshot
	selected bool
}

// contracts builds the scenario's cell. Identifiers start at base; the
// subject is base itself.
func (s scenario) contracts(base int64) []*analyticsv1.ContractSnapshot {
	others, acts := s.others, s.acts
	if others == 0 {
		others, acts = 9, 8
	}
	subject := root(base, s.name)
	subject.Payments = []*analyticsv1.Payment{payment(base, created.Add(days(2)), 10_000)}
	if s.change != nil {
		s.change(subject)
	}
	all := []*analyticsv1.ContractSnapshot{subject}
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

func paid(payments ...*analyticsv1.Payment) func(*analyticsv1.ContractSnapshot) {
	return func(s *analyticsv1.ContractSnapshot) { s.Payments = payments }
}

func paidAt(at time.Time, sum float64) func(*analyticsv1.ContractSnapshot) {
	return paid(payment(1, at, sum))
}

func compute(t *testing.T, contracts []*analyticsv1.ContractSnapshot) []map[string]any {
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
	signedIn2024 := func(paidAfter time.Duration) func(*analyticsv1.ContractSnapshot) {
		return func(s *analyticsv1.ContractSnapshot) {
			s.Contract.SignDate = stamp(signed2024)
			s.Payments = []*analyticsv1.Payment{payment(1, signed2024.Add(paidAfter), 10_000)}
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
			extra: func(subjectID int64, method string) []*analyticsv1.ContractSnapshot {
				changed := amendment(subjectID+50, subjectID, method)
				changed.Payments = []*analyticsv1.Payment{payment(1, created.Add(days(2)), 90_000)}
				return []*analyticsv1.ContractSnapshot{changed}
			},
		},
		{
			name:   "contract sum a tiyn under the minimum",
			change: func(s *analyticsv1.ContractSnapshot) { s.Contract.ContractSum = 99_999.99 },
		},
		{
			// One more contract keeps the cell at ten without the subject.
			name: "deleted contract", others: 10, acts: 8,
			change: func(s *analyticsv1.ContractSnapshot) { s.Contract.Deleted = true },
		},
		{
			name: "amendment record", others: 10, acts: 8,
			change: func(s *analyticsv1.ContractSnapshot) {
				s.Contract.RootId = s.GetContract().GetId() + 1
				s.Contract.ParentId = s.GetContract().GetId() + 1
			},
		},
		{name: "act on the contract", change: func(s *analyticsv1.ContractSnapshot) { withAct(s) }},
		{name: "only a deleted act on the contract", change: func(s *analyticsv1.ContractSnapshot) { withDeletedAct(s) }, selected: true},
		{
			name: "act on an amendment of the chain",
			extra: func(subjectID int64, method string) []*analyticsv1.ContractSnapshot {
				return []*analyticsv1.ContractSnapshot{withAct(amendment(subjectID+50, subjectID, method))}
			},
		},
		{name: "cell one contract short", others: 8, acts: 8},
		{name: "cell under the act coverage", others: 9, acts: 7},
		{
			name: "deleted contract does not fill the cell", others: 8, acts: 8,
			extra: func(subjectID int64, method string) []*analyticsv1.ContractSnapshot {
				deleted := withAct(root(subjectID+50, method))
				deleted.Contract.Deleted = true
				return []*analyticsv1.ContractSnapshot{deleted}
			},
		},
		{
			name: "amendment does not fill the cell", others: 8, acts: 8,
			extra: func(subjectID int64, method string) []*analyticsv1.ContractSnapshot {
				return []*analyticsv1.ContractSnapshot{withAct(amendment(subjectID+50, subjectID+1, method))}
			},
		},
		{
			name: "deleted act does not cover the cell", others: 8, acts: 7,
			extra: func(subjectID int64, method string) []*analyticsv1.ContractSnapshot {
				return []*analyticsv1.ContractSnapshot{withDeletedAct(root(subjectID+50, method))}
			},
		},
		{
			name: "act on an amendment covers the cell", others: 9, acts: 7,
			extra: func(subjectID int64, method string) []*analyticsv1.ContractSnapshot {
				// The eighth other contract has no act of its own.
				return []*analyticsv1.ContractSnapshot{withAct(amendment(subjectID+50, subjectID+8, method))}
			},
			selected: true,
		},
		{
			name: "window counts from the signing date",
			change: func(s *analyticsv1.ContractSnapshot) {
				s.Contract.SignDate = stamp(created.Add(days(10)))
				s.Payments = []*analyticsv1.Payment{payment(1, created.Add(days(35)), 10_000)}
			},
			selected: true,
		},
		{
			name: "creation date is ignored once signed",
			change: func(s *analyticsv1.ContractSnapshot) {
				s.Contract.SignDate = stamp(created.Add(-days(40)))
			},
		},
		{name: "window is 30 calendar days in Almaty", change: signedIn2024(days(30) + time.Hour), selected: true},
		{name: "window closes after 30 calendar days in Almaty", change: signedIn2024(days(30) + time.Hour + time.Second)},
	}

	var contracts []*analyticsv1.ContractSnapshot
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
		change: func(s *analyticsv1.ContractSnapshot) {
			s.Contract.SignDate = stamp(created.Add(days(1)))
			s.Payments = []*analyticsv1.Payment{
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
		"enstru_code_count":           int64(0),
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
	plan := func(id int64, code, unit, description string) *analyticsv1.ContractPlan {
		return &analyticsv1.ContractPlan{Id: id, RefEnstruCode: code, RefUnitsCode: unit, DescRu: description, IsActive: true}
	}
	planned := func(plans ...*analyticsv1.ContractPlan) func(*analyticsv1.ContractSnapshot) {
		return func(s *analyticsv1.ContractSnapshot) { s.Plans = plans }
	}
	inactive := plan(3, "999", "796", "Прочее")
	inactive.IsActive = false
	deleted := plan(4, "998", "796", "Прочее")
	deleted.IsDeleted = true
	fallback := plan(1, "171", "796", "")
	fallback.ExtraDescRu = "Бумага офисная"

	cases := []struct {
		name             string
		plans            []*analyticsv1.ContractPlan
		code, unit, text string
		codes            int64
	}{
		{name: "one item", plans: []*analyticsv1.ContractPlan{plan(1, "171", "796", "Бумага")}, code: "171", unit: "796", text: "Бумага", codes: 1},
		{
			name:  "items of one code and unit",
			plans: []*analyticsv1.ContractPlan{plan(1, " 171 ", "796", "Бумага Б"), plan(2, "171", "796", "Бумага А")},
			code:  "171", unit: "796", text: "Бумага А", codes: 1,
		},
		{name: "two codes", plans: []*analyticsv1.ContractPlan{plan(1, "171", "796", "Бумага"), plan(2, "172", "796", "Картон")}, codes: 2},
		{name: "two units", plans: []*analyticsv1.ContractPlan{plan(1, "171", "796", "Бумага"), plan(2, "171", "166", "Бумага")}, codes: 1},
		{
			name:  "inactive, deleted, and uncoded items are ignored",
			plans: []*analyticsv1.ContractPlan{plan(1, "171", "796", "Бумага"), inactive, deleted, plan(5, "  ", "166", "Без кода")},
			code:  "171", unit: "796", text: "Бумага", codes: 1,
		},
		{name: "extra description stands in for a missing one", plans: []*analyticsv1.ContractPlan{fallback}, code: "171", unit: "796", text: "Бумага офисная", codes: 1},
		{name: "no items"},
	}

	var contracts []*analyticsv1.ContractSnapshot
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
		if row["enstru_code_count"] != c.codes {
			t.Errorf("%s: enstru_code_count = %v, want %d", c.name, row["enstru_code_count"], c.codes)
		}
	}
}
