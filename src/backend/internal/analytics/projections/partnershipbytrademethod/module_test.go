package partnershipbytrademethod_test

import (
	"fmt"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/partnershipbytrademethod"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

var params = map[string]float64{"min_year": 2016, "max_year": 2026}

const (
	contest     = "Открытый конкурс"
	contestKk   = "Ашық конкурс"
	quotation   = "Запрос ценовых предложений"
	quotationKk = "Баға ұсыныстарын сұрату"
)

type facts struct {
	contracts []*analyticsv1.Contract
}

// add appends a contract of 2025 between the customer and the supplier with
// the trade method. It is an original one-year contract of the ordinary
// type, which makes the pair one the partnership indicator considers, unless
// change says otherwise.
func (f *facts) add(customer, supplier, method, methodKk string, change func(*analyticsv1.Contract)) *analyticsv1.Contract {
	id := int64(len(f.contracts) + 1)
	at := timestamppb.New(time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC))
	contract := &analyticsv1.Contract{
		Id: id, RootId: id, LastUpdateDate: at, Crdate: at,
		ContractSum: 100_000, FinYear: 2025, RegionId: 1,
		RefContractYearTypeId: 1, RefContractTypeId: 1,
		CustomerBin: customer, SupplierBin: supplier,
		FaktTradeName: method, FaktTradeNameKk: methodKk,
	}
	if change != nil {
		change(contract)
	}
	f.contracts = append(f.contracts, contract)
	return contract
}

// counts computes the step and returns pair counts keyed "method year".
func (f *facts) counts(t *testing.T) map[string]map[string]any {
	t.Helper()
	snapshots := make([]*analyticsv1.ContractSnapshot, 0, len(f.contracts))
	for _, contract := range f.contracts {
		snapshots = append(snapshots, &analyticsv1.ContractSnapshot{Contract: contract})
	}
	built := modtest.Run(t, modtest.Fixtures{Contracts: snapshots},
		modtest.Step{Module: partnershipbytrademethod.Module, Params: params})
	rows := make(map[string]map[string]any)
	for _, row := range built.Rows(t, partnershipbytrademethod.Module.Tables[0]) {
		rows[fmt.Sprintf("%v %v", row["trade_method"], row["fin_year"])] = row
	}
	return rows
}

func wantCounts(t *testing.T, rows map[string]map[string]any, want map[string]int64) {
	t.Helper()
	if len(rows) != len(want) {
		t.Errorf("want %d rows, got %d: %v", len(want), len(rows), rows)
	}
	for key, count := range want {
		if got := rows[key]["pair_count"]; got != count {
			t.Errorf("%s: want %d pairs, got %v", key, count, got)
		}
	}
}

func TestCountsEachPairOnceUnderEveryTradeMethodOfItsContracts(t *testing.T) {
	var f facts
	f.add("C1", "S1", contest, contestKk, nil)
	f.add("C1", "S1", contest, contestKk, nil)
	root := f.add("C1", "S2", contest, contestKk, nil)
	// An amendment brings its own trade method to a pair that qualifies.
	f.add("C1", "S2", quotation, quotationKk, func(c *analyticsv1.Contract) {
		c.RootId, c.ParentId = root.Id, root.Id
	})
	f.add("C1", "S2", "", "", nil) // no trade method
	f.add("C1", "S1", quotation, quotationKk, func(c *analyticsv1.Contract) { c.Deleted = true })

	rows := f.counts(t)
	wantCounts(t, rows, map[string]int64{contest + " 2025": 2, quotation + " 2025": 1})
	if got := rows[contest+" 2025"]["trade_method_kk"]; got != contestKk {
		t.Errorf("Kazakh name: want %q, got %v", contestKk, got)
	}
}

func TestCountsOnlyPairsWithAQualifyingContractInTheYear(t *testing.T) {
	cases := []struct {
		name   string
		change func(*analyticsv1.Contract)
	}{
		{"an amendment", func(c *analyticsv1.Contract) { c.RootId, c.ParentId = 99, 99 }},
		{"a multi-year contract", func(c *analyticsv1.Contract) { c.RefContractYearTypeId = 2 }},
		{"another contract type", func(c *analyticsv1.Contract) { c.RefContractTypeId = 2 }},
		{"a deleted contract", func(c *analyticsv1.Contract) { c.Deleted = true }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var f facts
			f.add("C1", "S1", contest, contestKk, nil)
			f.add("C2", "S2", contest, contestKk, tc.change)
			// A qualifying contract of another year does not qualify the pair.
			f.add("C2", "S2", quotation, quotationKk, func(c *analyticsv1.Contract) { c.FinYear = 2024 })

			wantCounts(t, f.counts(t), map[string]int64{contest + " 2025": 1, quotation + " 2024": 1})
		})
	}
}

func TestCountsTheYearsFrom2016ToTheLastYear(t *testing.T) {
	var f facts
	for _, year := range []int32{2015, 2016, 2026, 2027} {
		f.add("C1", "S1", contest, contestKk, func(c *analyticsv1.Contract) { c.FinYear = year })
	}

	wantCounts(t, f.counts(t), map[string]int64{contest + " 2016": 1, contest + " 2026": 1})
}

func TestCountsPairsWithoutASupplierBIN(t *testing.T) {
	var f facts
	f.add("C1", "", contest, contestKk, nil)

	wantCounts(t, f.counts(t), map[string]int64{contest + " 2025": 1})
}
