package seasonalyearendspike_test

import (
	"crypto/md5" //nolint:gosec // The key is an identifier, not a secret.
	"encoding/hex"
	"fmt"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/seasonalyearendspike"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
)

const (
	customerBIN = "100000000001"
	tradeMethod = "Открытый конкурс"
)

// almaty is the fixed offset of Asia/Almaty.
var almaty = time.FixedZone("Asia/Almaty", 5*60*60)

// asOf is the instant from which fixture payments are too recent to count.
var asOf = time.Date(2026, 6, 1, 0, 0, 0, 0, almaty)

// on is noon in Almaty on a day of 2025.
func on(month time.Month, day int) time.Time {
	return time.Date(2025, month, day, 12, 0, 0, 0, almaty)
}

type pay struct {
	at  time.Time
	sum float64
}

// contract is a root contract of the one-year purchase type between the
// fixture customer and the given supplier, with the given payments.
func contract(id int64, supplierBIN string, payments ...pay) *argusv1.ContractSnapshot {
	stamp := timestamppb.New(on(time.January, 10))
	snapshot := &argusv1.ContractSnapshot{
		Contract: &argusv1.Contract{
			Id: id, RootId: id, LastUpdateDate: stamp, Crdate: stamp,
			ContractNumberSys: fmt.Sprintf("N-%d", id), ContractSum: 100_000, FinYear: 2025, RegionId: 7,
			RefContractYearTypeId: 1, RefContractTypeId: 1,
			CustomerBin: customerBIN, SupplierBin: supplierBIN,
			FaktTradeName: tradeMethod, TrdBuyId: 9000 + id, TrdBuyNumberAnno: fmt.Sprintf("ANNO-%d", id),
		},
		Customer: &argusv1.Company{Pid: 1, Bin: customerBIN, NameRu: "Акимат"},
		Supplier: &argusv1.Company{Pid: id + 1, Bin: supplierBIN, NameRu: "ТОО " + supplierBIN},
	}
	for i, p := range payments {
		snapshot.Payments = append(snapshot.Payments, &argusv1.Payment{
			Id: int64(i + 1), PaySum: p.sum, PayDate: timestamppb.New(p.at),
		})
	}
	return snapshot
}

// onThresholds are payments exactly on every threshold of the fixture
// parameters: three payments, 1000 in total, 40% of it in December.
func onThresholds() []pay {
	return []pay{{on(time.June, 5), 300}, {on(time.July, 5), 300}, {on(time.December, 5), 400}}
}

func compute(t *testing.T, contracts ...*argusv1.ContractSnapshot) *modtest.Built {
	t.Helper()
	return computeAsOf(t, asOf, contracts...)
}

func computeAsOf(t *testing.T, asOf time.Time, contracts ...*argusv1.ContractSnapshot) *modtest.Built {
	t.Helper()
	return modtest.Run(t, modtest.Fixtures{Contracts: contracts}, modtest.Step{
		Module: seasonalyearendspike.Module,
		Params: map[string]float64{
			"min_total_sum": 1000, "min_payment_count": 3, "december_share_threshold": 0.4,
			"as_of_exclusive": float64(asOf.Unix()),
		},
	})
}

// bySupplier indexes the main table by supplier and year.
func bySupplier(t *testing.T, built *modtest.Built) map[string]map[string]any {
	t.Helper()
	rows := make(map[string]map[string]any)
	for _, row := range built.Rows(t, seasonalyearendspike.Module.Tables[0]) {
		key := fmt.Sprintf("%v/%v", row["supplier_bin"], row["year"])
		if _, duplicate := rows[key]; duplicate {
			t.Fatalf("more than one row for %s", key)
		}
		rows[key] = row
	}
	return rows
}

func TestSelectsGroupsOnEachRuleOfTheDefinition(t *testing.T) {
	change := func(snapshot *argusv1.ContractSnapshot, apply func(*argusv1.Contract)) *argusv1.ContractSnapshot {
		apply(snapshot.GetContract())
		return snapshot
	}
	cases := []struct {
		name     string
		supplier string
		contract *argusv1.ContractSnapshot
		want     bool
	}{
		{"on every threshold", "200000000001", contract(1, "200000000001", onThresholds()...), true},
		{
			"total just below the minimum", "200000000002",
			contract(2, "200000000002", pay{on(time.June, 5), 300}, pay{on(time.July, 5), 299.99}, pay{on(time.December, 5), 400}),
			false,
		},
		{
			"one payment too few", "200000000003",
			contract(3, "200000000003", pay{on(time.June, 5), 600}, pay{on(time.December, 5), 400}),
			false,
		},
		{
			"December share just below the threshold", "200000000004",
			contract(4, "200000000004", pay{on(time.June, 5), 300}, pay{on(time.July, 5), 300.01}, pay{on(time.December, 5), 399.99}),
			false,
		},
		{
			"an amendment, not a root contract", "200000000005",
			change(contract(5, "200000000005", onThresholds()...), func(c *argusv1.Contract) { c.RootId, c.ParentId = 1, 1 }),
			false,
		},
		{
			"a root contract that names a parent", "200000000006",
			change(contract(6, "200000000006", onThresholds()...), func(c *argusv1.Contract) { c.ParentId = 1 }),
			false,
		},
		{
			"not a one-year contract", "200000000007",
			change(contract(7, "200000000007", onThresholds()...), func(c *argusv1.Contract) { c.RefContractYearTypeId = 2 }),
			false,
		},
		{
			"not a purchase contract", "200000000008",
			change(contract(8, "200000000008", onThresholds()...), func(c *argusv1.Contract) { c.RefContractTypeId = 2 }),
			false,
		},
		{
			// Counting the refund would bring the total to 500 and the group out.
			"a refund is not a payment", "200000000009",
			contract(9, "200000000009", append(onThresholds(), pay{on(time.August, 5), -500})...),
			true,
		},
	}

	contracts := make([]*argusv1.ContractSnapshot, 0, len(cases))
	for _, c := range cases {
		contracts = append(contracts, c.contract)
	}
	rows := bySupplier(t, compute(t, contracts...))
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, got := rows[c.supplier+"/2025"]; got != c.want {
				t.Errorf("selected = %v, want %v", got, c.want)
			}
		})
	}
}

func TestLeavesOutPaymentsDatedFromTheAsOfInstant(t *testing.T) {
	cutoff := time.Date(2025, time.December, 20, 0, 0, 0, 0, almaty)
	// Each group qualifies only if its December payment is counted.
	rows := bySupplier(t, computeAsOf(t, cutoff,
		contract(1, "200000000001", pay{on(time.June, 5), 300}, pay{on(time.July, 5), 300}, pay{cutoff.Add(-time.Second), 400}),
		contract(2, "200000000002", pay{on(time.June, 5), 300}, pay{on(time.July, 5), 300}, pay{cutoff, 400}),
	))
	if rows["200000000001/2025"] == nil {
		t.Error("a payment one second before the as-of instant was left out")
	}
	if row := rows["200000000002/2025"]; row != nil {
		t.Errorf("a payment dated at the as-of instant was counted: %v", row)
	}
}

func TestTakesYearAndMonthFromTheAlmatyCalendar(t *testing.T) {
	rows := bySupplier(t, compute(t,
		// 00:30 on 1 December in Almaty is still 30 November in UTC.
		contract(1, "200000000001",
			pay{on(time.June, 5), 300}, pay{on(time.July, 5), 300},
			pay{time.Date(2025, 11, 30, 19, 30, 0, 0, time.UTC), 400}),
		// 00:30 on 1 January 2026 in Almaty is still December 2025 in UTC: the
		// payment belongs to 2026 and the 2025 group is left with no December.
		contract(2, "200000000002",
			pay{on(time.June, 5), 300}, pay{on(time.July, 5), 300}, pay{on(time.August, 5), 300},
			pay{time.Date(2025, 12, 31, 19, 30, 0, 0, time.UTC), 800}),
	))
	if row := rows["200000000001/2025"]; row == nil || row["december_sum"] != 400.0 {
		t.Errorf("payment at 00:30 on 1 December Almaty: row = %v, want December sum 400", row)
	}
	if row := rows["200000000002/2025"]; row != nil {
		t.Errorf("payment at 00:30 on 1 January Almaty counted as December 2025: %v", row)
	}
}

func TestGroupsPaymentsByPairRegionYearAndTradeMethod(t *testing.T) {
	// Each contract alone has too few payments; together two of them qualify.
	first := contract(1, "200000000001", pay{on(time.June, 5), 600})
	second := contract(2, "200000000001", pay{on(time.December, 5), 199.9}, pay{on(time.December, 6), 200.1})
	otherRegion := contract(3, "200000000002", pay{on(time.June, 5), 600})
	otherRegionRest := contract(4, "200000000002", pay{on(time.December, 5), 200}, pay{on(time.December, 6), 200})
	otherRegionRest.Contract.RegionId = 8
	otherMethod := contract(5, "200000000003", pay{on(time.June, 5), 600})
	otherMethodRest := contract(6, "200000000003", pay{on(time.December, 5), 200}, pay{on(time.December, 6), 200})
	otherMethodRest.Contract.FaktTradeName = "Из одного источника"

	built := compute(t, first, second, otherRegion, otherRegionRest, otherMethod, otherMethodRest)
	rows := bySupplier(t, built)
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want only the pair with one region and trade method: %v", len(rows), rows)
	}
	row := rows["200000000001/2025"]
	key := md5.Sum([]byte(customerBIN + "|200000000001|7|2025|" + tradeMethod)) //nolint:gosec // identifier
	want := map[string]any{
		"evidence_key": hex.EncodeToString(key[:]),
		"customer_bin": customerBIN, "customer_name": "Акимат",
		"supplier_bin": "200000000001", "supplier_name": "ТОО 200000000001",
		"year": int64(2025), "region_id": int64(7), "fakt_trade_name": tradeMethod,
		"total_sum": 1000.0, "december_sum": 400.0, "december_share": 0.4, "average_month_sum": 600.0 / 11,
		"payment_count": int64(3), "december_payment_count": int64(2), "contract_count": int64(2),
	}
	for column, value := range want {
		if row[column] != value {
			t.Errorf("%s = %v, want %v", column, row[column], value)
		}
	}
	if got, _ := row["contract_ids"].([]int64); !slices.Equal(got, []int64{1, 2}) {
		t.Errorf("contract_ids = %v, want [1 2]", row["contract_ids"])
	}
	if got, _ := row["trd_buy_ids"].([]int64); !slices.Equal(got, []int64{9001, 9002}) {
		t.Errorf("trd_buy_ids = %v, want [9001 9002]", row["trd_buy_ids"])
	}
	if got, _ := row["trd_buy_number_annos"].([]string); !slices.Equal(got, []string{"ANNO-1", "ANNO-2"}) {
		t.Errorf("trd_buy_number_annos = %v, want [ANNO-1 ANNO-2]", row["trd_buy_number_annos"])
	}

	// Evidence: every payment of the group, with what its contract was paid.
	payments := built.Rows(t, seasonalyearendspike.Module.Tables[1])
	if len(payments) != 3 {
		t.Fatalf("got %d evidence payments, want 3", len(payments))
	}
	wantPayments := []struct {
		contract    int64
		sum, total  float64
		inDecember  bool
		contractRef string
	}{{1, 600, 600, false, "N-1"}, {2, 199.9, 400, true, "N-2"}, {2, 200.1, 400, true, "N-2"}}
	for i, p := range wantPayments {
		got := payments[i]
		if got["evidence_key"] != row["evidence_key"] || got["contract_id"] != p.contract ||
			got["pay_sum"] != p.sum || got["contract_payment_sum"] != p.total ||
			got["in_december"] != p.inDecember || got["contract_number_sys"] != p.contractRef ||
			got["region_id"] != int64(7) {
			t.Errorf("evidence payment %d = %v, want %+v", i, got, p)
		}
	}
}

// TestParityOnSlice computes the indicator on the real-data slice with
// production thresholds, as of the start of 15 October 2026 in Almaty. Compare
// the tables with PostgreSQL afterwards; see src/backend/internal/argus/PORTING.md.
func TestParityOnSlice(t *testing.T) {
	built := modtest.OnSlice(t, modtest.Step{
		Module: seasonalyearendspike.Module,
		Params: map[string]float64{
			"min_total_sum": 10_000_000, "min_payment_count": 3, "december_share_threshold": 0.4,
			"as_of_exclusive": float64(time.Date(2026, 10, 15, 0, 0, 0, 0, almaty).Unix()),
		},
	})
	if rows := built.Rows(t, seasonalyearendspike.Module.Tables[0]); len(rows) == 0 {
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
			contract(1, "200000000001", onThresholds()...),
			contract(2, "200000000002", onThresholds()...),
		)
		return rowIDs(t, built.Rows(t, seasonalyearendspike.Module.Tables[0]))
	}
	first, second := build(), build()
	if len(first) != 2 {
		t.Fatalf("%d rows, want 2", len(first))
	}
	if !slices.Equal(first, second) {
		t.Errorf("identifiers changed between builds of the same facts: %v, then %v", first, second)
	}
}
