package directawardconcentration_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/directawardconcentration"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/query"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	direct      = "Из одного источника путем прямого заключения договора"
	directFood  = "Из одного источника путем прямого заключения договора по питанию обучающихся"
	competitive = "Открытый конкурс"

	main  = "200000000001"
	other = "200000000002"
)

// fixtures collects contracts and numbers them.
type fixtures struct {
	contracts []*analyticsv1.ContractSnapshot
}

// add appends a root contract of the customer with one planned item and
// returns it for adjustment.
func (f *fixtures) add(customer, supplier, method, code string, amount float64) *analyticsv1.ContractSnapshot {
	id := int64(len(f.contracts) + 1)
	at := timestamppb.New(time.Date(2025, 3, 10, 6, 0, 0, 0, time.UTC))
	snapshot := &analyticsv1.ContractSnapshot{
		Contract: &analyticsv1.Contract{
			Id: id, RootId: id, LastUpdateDate: at, Crdate: at, FinYear: 2025, RegionId: 1,
			CustomerBin: customer, SupplierBin: supplier, FaktTradeName: method,
			TrdBuyId: 9000 + id, TrdBuyNumberAnno: "ANNO-" + customer,
		},
		Plans:    []*analyticsv1.ContractPlan{{Id: id * 10, RefEnstruCode: code, Amount: amount, IsActive: true}},
		Customer: &analyticsv1.Company{Pid: 1, Bin: customer, NameRu: "Заказчик " + customer},
	}
	if supplier != "" {
		snapshot.Supplier = &analyticsv1.Company{Pid: 2, Bin: supplier, NameRu: "Поставщик " + supplier}
	}
	f.contracts = append(f.contracts, snapshot)
	return snapshot
}

// category adds the usual shape for a customer: three direct contracts with
// the main supplier, one direct contract with another supplier, and one
// competitive contract, all in ENSTRU prefix 1234.
func (f *fixtures) category(customer string, each, otherDirect, competed float64) []*analyticsv1.ContractSnapshot {
	return []*analyticsv1.ContractSnapshot{
		f.add(customer, main, direct, "123410", each),
		f.add(customer, main, direct, "123420", each),
		f.add(customer, main, direct, "123430", each),
		f.add(customer, other, direct, "123440", otherDirect),
		f.add(customer, "", competitive, "123450", competed),
	}
}

func compute(t *testing.T, f *fixtures) map[string]map[string]any {
	t.Helper()
	built := modtest.Run(t, modtest.Fixtures{Contracts: f.contracts},
		modtest.Step{Module: directawardconcentration.Module})
	byCustomer := make(map[string]map[string]any)
	for _, row := range built.Rows(t, directawardconcentration.Module.Tables[0]) {
		customer, _ := row["customer_bin"].(string)
		if _, duplicate := byCustomer[customer]; duplicate {
			t.Fatalf("customer %s has more than one row", customer)
		}
		byCustomer[customer] = row
	}
	return byCustomer
}

func expect(t *testing.T, row map[string]any, want map[string]any) {
	t.Helper()
	for column, value := range want {
		if !reflect.DeepEqual(row[column], value) {
			t.Errorf("%s = %#v, want %#v", column, row[column], value)
		}
	}
}

// Each customer is one case: the definition's conditions are independent per
// customer, so one build checks all of them.
func TestStepAppliesEveryThreshold(t *testing.T) {
	f := &fixtures{}

	// Exactly on both share thresholds: 14M of 20M direct (70%), 8.4M of the
	// 14M with the main supplier (60%).
	f.category("on-shares", 2_800_000, 5_600_000, 6_000_000)
	// Another prefix of the same customer is another category.
	f.add("on-shares", "", competitive, "999910", 100_000_000)

	f.category("direct-share-below", 2_800_000, 5_600_000, 6_000_000.01)
	f.category("supplier-share-below", 2_800_000, 5_600_000.01, 5_999_999.99)

	// Exactly 10M awarded directly, and one cent less.
	f.category("on-direct-amount", 2_000_000, 4_000_000, 0.01)
	f.category("direct-amount-below", 2_000_000, 3_999_999.99, 0.01)

	// Two contracts with the main supplier holding the same money.
	twoContracts := f.category("two-contracts", 4_200_000, 5_600_000, 6_000_000)
	twoContracts[2].Contract.SupplierBin = other

	// The same money through a competitive method is not a direct award.
	for _, snapshot := range f.category("competitive", 2_800_000, 5_600_000, 6_000_000) {
		snapshot.Contract.FaktTradeName = competitive
	}
	// Every direct-award method counts.
	f.category("other-direct-method", 2_800_000, 5_600_000, 6_000_000)[0].Contract.FaktTradeName = directFood

	// Direct contracts without a supplier are never a row of their own.
	for _, snapshot := range f.category("no-supplier", 2_800_000, 5_600_000, 6_000_000)[:3] {
		snapshot.Contract.SupplierBin = ""
		snapshot.Supplier = nil
	}

	rows := compute(t, f)

	for _, customer := range []string{"on-shares", "on-direct-amount", "other-direct-method"} {
		if _, found := rows[customer]; !found {
			t.Errorf("%s: no row, want one", customer)
		}
	}
	for _, customer := range []string{
		"direct-share-below", "supplier-share-below", "direct-amount-below",
		"two-contracts", "competitive", "no-supplier",
	} {
		if row, found := rows[customer]; found {
			t.Errorf("%s: unexpected row %v", customer, row)
		}
	}

	expect(t, rows["on-shares"], map[string]any{
		"evidence_key":            "0da05c00effa90547b88e9719b836c16",
		"supplier_bin":            main,
		"customer_name":           "Заказчик on-shares",
		"supplier_name":           "Поставщик " + main,
		"ref_enstru_prefix":       "1234",
		"fin_year":                int64(2025),
		"region_id":               int64(1),
		"region_ids":              []int64{1},
		"direct_amount":           8_400_000.0,
		"category_direct_amount":  14_000_000.0,
		"category_total_amount":   20_000_000.0,
		"supplier_share":          0.6,
		"strict_direct_share":     0.7,
		"supplier_contract_count": int64(3),
		"direct_contract_count":   int64(4),
		"supplier_count":          int64(2),
		"contract_ids":            []int64{1, 2, 3},
		"methods":                 []string{direct},
		"contract_months":         []int64{3},
		"trd_buy_ids":             []int64{9001, 9002, 9003},
		"trd_buy_number_annos":    []string{"ANNO-on-shares"},
	})
	expect(t, rows["on-direct-amount"], map[string]any{"category_direct_amount": 10_000_000.0})
}

func TestStepCountsOnlyCurrentPlansOfRootContracts(t *testing.T) {
	f := &fixtures{}

	amendment := f.category("amendment", 2_800_000, 5_600_000, 6_000_000)[2].Contract
	amendment.RootId, amendment.ParentId = 1, 1

	f.category("deleted-plan", 2_800_000, 5_600_000, 6_000_000)[2].Plans[0].IsDeleted = true
	f.category("inactive-plan", 2_800_000, 5_600_000, 6_000_000)[2].Plans[0].IsActive = false
	f.category("no-code", 2_800_000, 5_600_000, 6_000_000)[2].Plans[0].RefEnstruCode = "  "
	f.category("another-year", 2_800_000, 5_600_000, 6_000_000)[2].Contract.FinYear = 2024

	for customer, row := range compute(t, f) {
		t.Errorf("%s: unexpected row %v", customer, row)
	}
}

func TestStepValuesPlannedItems(t *testing.T) {
	f := &fixtures{}
	contracts := f.category("fallbacks", 2_800_000, 5_600_000, 6_000_000)
	// The code is trimmed before its prefix is taken.
	contracts[0].Plans[0].RefEnstruCode = "  1234"
	// sum1 stands in for a missing amount, then price times quantity. 0.29 is
	// not exact in binary; the product must still be exact.
	contracts[1].Plans[0].Amount, contracts[1].Plans[0].Sum1 = 0, 2_800_000
	contracts[2].Plans[0].Amount = 0
	contracts[2].Plans[0].Price, contracts[2].Plans[0].Count = 10_000_000, 0.29
	// A negative amount is not replaced by sum1, and the item is not counted.
	contracts[4].Plans = append(contracts[4].Plans, &analyticsv1.ContractPlan{
		Id: 999, RefEnstruCode: "123460", Amount: -5, Sum1: 50_000_000, IsActive: true,
	})
	// Two items of one contract in the category are one contract.
	contracts[0].Plans[0].Amount = 1_400_000
	contracts[0].Plans = append(contracts[0].Plans, &analyticsv1.ContractPlan{
		Id: 998, RefEnstruCode: "123499", Amount: 1_500_000, IsActive: true,
	})

	expect(t, compute(t, f)["fallbacks"], map[string]any{
		"direct_amount":           8_600_000.0,
		"category_direct_amount":  14_200_000.0,
		"category_total_amount":   20_200_000.0,
		"supplier_contract_count": int64(3),
		"direct_contract_count":   int64(4),
	})
}

func TestStepListsEvidenceForFilters(t *testing.T) {
	f := &fixtures{}
	contracts := f.category("evidence", 2_800_000, 5_600_000, 6_000_000)
	contracts[1].Contract.RegionId = 2
	// 31 March 20:00 UTC is 1 April in Almaty.
	contracts[2].Contract.Crdate = timestamppb.New(time.Date(2025, 3, 31, 20, 0, 0, 0, time.UTC))
	contracts[2].Contract.TrdBuyId = 0
	contracts[2].Contract.TrdBuyNumberAnno = ""

	expect(t, compute(t, f)["evidence"], map[string]any{
		"region_id":            int64(0),
		"region_ids":           []int64{1, 2},
		"contract_months":      []int64{3, 4},
		"trd_buy_ids":          []int64{9001, 9002},
		"trd_buy_number_annos": []string{"ANNO-evidence"},
	})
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
		f := &fixtures{}
		f.category("first", 2_800_000, 5_600_000, 6_000_000)
		f.category("second", 2_800_000, 5_600_000, 6_000_000)
		built := modtest.Run(t, modtest.Fixtures{Contracts: f.contracts},
			modtest.Step{Module: directawardconcentration.Module})
		return rowIDs(t, built.Rows(t, directawardconcentration.Module.Tables[0]))
	}
	first, second := build(), build()
	if len(first) != 2 {
		t.Fatalf("%d rows, want 2", len(first))
	}
	if !slices.Equal(first, second) {
		t.Errorf("identifiers changed between builds of the same facts: %v, then %v", first, second)
	}
}

// The row is read by a caller of any of its regions, who is shown only the
// contracts of their own. A search must not tell of the others.
func TestARestrictedCallerDoesNotFindARowByAContractOfAnotherRegion(t *testing.T) {
	f := &fixtures{}
	hidden := f.category("regions", 2_800_000, 5_600_000, 6_000_000)[1].Contract
	hidden.RegionId, hidden.TrdBuyNumberAnno, hidden.FaktTradeName = 2, "HIDDEN-1", directFood
	hidden.Crdate = timestamppb.New(time.Date(2025, 5, 10, 6, 0, 0, 0, time.UTC))

	built := modtest.Run(t, modtest.Fixtures{Contracts: f.contracts},
		modtest.Step{Module: directawardconcentration.Module})
	table := directawardconcentration.Module.Tables[0]
	for _, test := range []struct {
		column      string
		op          query.Operator
		own, hidden any
	}{
		{"contract_ids", query.StartsWith, "1", "2"},
		{"trd_buy_ids", query.HasAny, int64(9001), int64(9002)},
		{"trd_buy_number_annos", query.StartsWith, "anno", "hidden"},
		{"methods", query.HasAny, direct, directFood},
		{"contract_months", query.HasAny, int64(3), int64(5)},
		{"region_ids", query.HasAny, int64(1), int64(2)},
	} {
		if !built.Found(t, table, 1, query.Condition{Column: test.column, Op: test.op, Values: []any{test.own}}) {
			t.Errorf("%s: the caller's own contract does not find the row", test.column)
		}
		if built.Found(t, table, 1, query.Condition{Column: test.column, Op: test.op, Values: []any{test.hidden}}) {
			t.Errorf("%s: a contract of another region finds the row", test.column)
		}
		if !built.Found(t, table, 2, query.Condition{Column: test.column, Op: test.op, Values: []any{test.hidden}}) {
			t.Errorf("%s: a caller of the other region does not find the row", test.column)
		}
	}
}
