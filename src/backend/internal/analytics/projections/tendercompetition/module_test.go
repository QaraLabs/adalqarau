package tendercompetition_test

import (
	"fmt"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/tendercompetition"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// The last bucket is "3+" so that fixtures stay small.
var params = map[string]float64{"max_participants": 3, "min_year": 2016, "max_year": 2026}

const (
	direct    = "Из одного источника путем прямого заключения договора"
	notDirect = "Открытый конкурс"
)

type facts struct {
	contracts []*analyticsv1.ContractSnapshot
	tenders   []*analyticsv1.TenderSnapshot
}

// contract appends a contract of the tender in the year with the trade method.
func (f *facts) contract(tender int64, year int32, method string) {
	id := int64(len(f.contracts) + 1)
	at := timestamppb.New(time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC))
	f.contracts = append(f.contracts, &analyticsv1.ContractSnapshot{Contract: &analyticsv1.Contract{
		Id: id, RootId: id, LastUpdateDate: at, Crdate: at, TrdBuyId: tender,
		ContractSum: 100_000, FinYear: year, RegionId: 1,
		CustomerBin: "C1", SupplierBin: "S1", FaktTradeName: method,
	}})
}

// tender appends a tender with one application per supplier BIN given.
func (f *facts) tender(id int64, suppliers ...string) {
	participants := make([]*analyticsv1.TenderParticipant, 0, len(suppliers))
	for i, bin := range suppliers {
		participants = append(participants, &analyticsv1.TenderParticipant{Id: int64(i + 1), SupplierBin: bin})
	}
	f.tenders = append(f.tenders, &analyticsv1.TenderSnapshot{TrdBuyId: id, Participants: participants})
}

func (f *facts) build(t *testing.T) *modtest.Built {
	t.Helper()
	return modtest.Run(t, modtest.Fixtures{Contracts: f.contracts, Tenders: f.tenders},
		modtest.Step{Module: tendercompetition.Module, Params: params})
}

// competition reads tender_competition keyed "exclude year".
func competition(t *testing.T, built *modtest.Built) map[string]map[string]any {
	t.Helper()
	rows := make(map[string]map[string]any)
	for _, row := range built.Rows(t, tendercompetition.Module.Tables[0]) {
		rows[fmt.Sprintf("%v %v", row["exclude_direct_procurement"], row["fin_year"])] = row
	}
	return rows
}

// distribution reads participant_distribution keyed "exclude bucket".
func distribution(t *testing.T, built *modtest.Built) map[string]map[string]any {
	t.Helper()
	rows := make(map[string]map[string]any)
	for _, row := range built.Rows(t, tendercompetition.Module.Tables[1]) {
		rows[fmt.Sprintf("%v %v", row["exclude_direct_procurement"], row["participant_count"])] = row
	}
	return rows
}

func wantRow(t *testing.T, rows map[string]map[string]any, key string, values map[string]any) {
	t.Helper()
	row, ok := rows[key]
	if !ok {
		t.Errorf("no row %q in %v", key, rows)
		return
	}
	for column, value := range values {
		if row[column] != value {
			t.Errorf("row %q, %s: want %v, got %v", key, column, value, row[column])
		}
	}
}

func TestAveragesDistinctParticipantsOfTheYearsTenders(t *testing.T) {
	var f facts
	f.tender(1, "S1", "S2", "S2") // two distinct suppliers
	f.contract(1, 2025, notDirect)
	f.contract(1, 2025, notDirect) // one tender, however many contracts
	f.tender(2, "S1", "S2", "S3", "S4")
	f.contract(2, 2025, notDirect)
	f.contract(3, 2025, notDirect) // no participants: counts as one
	f.contract(0, 2025, notDirect) // no tender
	f.tender(4, "S1")
	f.contract(4, 2015, notDirect) // outside the year range

	rows := competition(t, f.build(t))
	if len(rows) != 2 {
		t.Fatalf("want the two rows of 2025, got %v", rows)
	}
	// Seven participants over three tenders, to four decimals.
	all := map[string]any{"total_tenders": int64(3), "avg_participants": 2.3333}
	wantRow(t, rows, "false 2025", all)
	wantRow(t, rows, "true 2025", all)
}

func TestLeavesOutTendersWithADirectContractOfTheYear(t *testing.T) {
	var f facts
	f.tender(1, "S1", "S2")
	f.contract(1, 2025, notDirect)
	f.contract(1, 2025, direct)
	f.tender(2, "S1", "S2", "S3", "S4")
	f.contract(2, 2025, notDirect)
	f.contract(2, 2024, direct) // direct in another year only
	f.tender(3, "S1")
	f.contract(3, 2024, direct)

	rows := competition(t, f.build(t))
	wantRow(t, rows, "false 2025", map[string]any{"total_tenders": int64(2), "avg_participants": 3.0})
	wantRow(t, rows, "true 2025", map[string]any{"total_tenders": int64(1), "avg_participants": 4.0})
	// A year without tenders that are not direct averages 1 over none.
	wantRow(t, rows, "false 2024", map[string]any{"total_tenders": int64(2), "avg_participants": 2.5})
	wantRow(t, rows, "true 2024", map[string]any{"total_tenders": int64(0), "avg_participants": 1.0})
}

func TestRoundsTheAverageHalfAwayFromZeroToFourDecimals(t *testing.T) {
	var f facts
	// 33 participants over 32 tenders is 1.03125.
	f.tender(1, "S1", "S2")
	f.contract(1, 2025, notDirect)
	for tender := int64(2); tender <= 32; tender++ {
		f.contract(tender, 2025, notDirect)
	}

	rows := competition(t, f.build(t))
	wantRow(t, rows, "false 2025", map[string]any{"total_tenders": int64(32), "avg_participants": 1.0313})
}

func TestDistributesEveryTenderWithParticipantsByCount(t *testing.T) {
	var f facts
	f.tender(1, "S1")
	f.tender(2, "S1", "S1") // one distinct supplier
	f.tender(3, "S1", "S2")
	f.tender(4, "S1", "S2", "S3") // the last bucket starts at three
	f.tender(5, "S1", "S2", "S3", "S4")
	f.contract(5, 2025, notDirect)
	f.contract(5, 2015, direct) // direct in any year
	f.tender(6, "S1")
	f.contract(6, 2025, notDirect)
	f.contract(7, 2025, notDirect) // no participants: not in the distribution

	rows := distribution(t, f.build(t))
	if len(rows) != 6 {
		t.Fatalf("want 6 rows, got %v", rows)
	}
	wantRow(t, rows, "false 1", map[string]any{"tender_count": int64(3), "label": "1", "total_tenders": int64(6)})
	wantRow(t, rows, "false 2", map[string]any{"tender_count": int64(1), "label": "2", "total_tenders": int64(6)})
	wantRow(t, rows, "false 3", map[string]any{"tender_count": int64(2), "label": "3+", "total_tenders": int64(6)})
	wantRow(t, rows, "true 1", map[string]any{"tender_count": int64(3), "total_tenders": int64(5)})
	wantRow(t, rows, "true 2", map[string]any{"tender_count": int64(1), "total_tenders": int64(5)})
	wantRow(t, rows, "true 3", map[string]any{"tender_count": int64(1), "label": "3+", "total_tenders": int64(5)})
}
