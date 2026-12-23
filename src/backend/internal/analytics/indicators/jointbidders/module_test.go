package jointbidders_test

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/jointbidders"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/query"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// scene collects the facts of a test. Tenders are created with one root
// contract in March 2025, region 1, awarded to the first participant.
type scene struct {
	fixtures     modtest.Fixtures
	lastContract int64
}

func day(year int, month time.Month, dayOfMonth int) *timestamppb.Timestamp {
	return timestamppb.New(time.Date(year, month, dayOfMonth, 6, 0, 0, 0, time.UTC))
}

// participants registers who applied to a tender, without any contract.
func (s *scene) participants(tender int64, bins ...string) {
	snapshot := &analyticsv1.TenderSnapshot{TrdBuyId: tender}
	for i, bin := range bins {
		snapshot.Participants = append(snapshot.Participants,
			&analyticsv1.TenderParticipant{Id: tender*1000 + int64(i), SupplierBin: bin})
	}
	s.fixtures.Tenders = append(s.fixtures.Tenders, snapshot)
}

// contract adds a root contract to a tender.
func (s *scene) contract(tender int64, supplier string) *analyticsv1.Contract {
	s.lastContract++
	contract := &analyticsv1.Contract{
		Id: s.lastContract, RootId: s.lastContract, TrdBuyId: tender,
		LastUpdateDate: day(2025, time.March, 10), Crdate: day(2025, time.March, 10),
		FinYear: 2025, RegionId: 1, CustomerBin: "CUSTOMER", SupplierBin: supplier,
	}
	s.fixtures.Contracts = append(s.fixtures.Contracts, &analyticsv1.ContractSnapshot{Contract: contract})
	return contract
}

// tenders adds count tenders starting at first, each with the given
// participants and one contract, and returns the contracts.
func (s *scene) tenders(first int64, count int, bins ...string) []*analyticsv1.Contract {
	contracts := make([]*analyticsv1.Contract, count)
	for i := range count {
		tender := first + int64(i)
		s.participants(tender, bins...)
		contracts[i] = s.contract(tender, bins[0])
	}
	return contracts
}

func (s *scene) plan(contract *analyticsv1.Contract, enstruCode string) {
	for _, snapshot := range s.fixtures.Contracts {
		if snapshot.GetContract() == contract {
			snapshot.Plans = append(snapshot.Plans, &analyticsv1.ContractPlan{
				Id: contract.GetId()*100 + int64(len(snapshot.GetPlans())), RefEnstruCode: enstruCode, IsActive: true,
			})
		}
	}
}

// withdrawLastPlan marks the item planned last as no longer active.
func (s *scene) withdrawLastPlan(contract *analyticsv1.Contract) {
	for _, snapshot := range s.fixtures.Contracts {
		if snapshot.GetContract() == contract {
			snapshot.Plans[len(snapshot.Plans)-1].IsActive = false
		}
	}
}

// compute runs the step with the window ending in December 2025.
func (s *scene) compute(t *testing.T, threshold float64) result {
	t.Helper()
	built := modtest.Run(t, s.fixtures, modtest.Step{
		Module: jointbidders.Module,
		Params: map[string]float64{
			jointbidders.ParamThreshold:    threshold,
			jointbidders.ParamThroughYear:  2025,
			jointbidders.ParamThroughMonth: 12,
		},
	})
	read := func(table module.Table, key func(row map[string]any) string) map[string]map[string]any {
		rows := make(map[string]map[string]any)
		for _, row := range built.Rows(t, table) {
			rows[key(row)] = row
		}
		return rows
	}
	members := func(row map[string]any) string {
		name := fmt.Sprintf("%v+%v", row["participant_bin_1"], row["participant_bin_2"])
		if third, ok := row["participant_bin_3"].(string); ok && third != "" {
			name += "+" + third
		}
		return name
	}
	period := func(row map[string]any) string {
		return fmt.Sprintf("%s@%v-%v", members(row), row["year"], row["month"])
	}
	return result{
		pairs:     read(jointbidders.Module.Tables[0], period),
		triples:   read(jointbidders.Module.Tables[1], period),
		collusion: read(jointbidders.Module.Tables[2], members),
	}
}

// result holds the rows of each table: pairs and triples by
// "BIN+BIN@year-month", collusion groups by "BIN+BIN".
type result struct {
	pairs, triples, collusion map[string]map[string]any
}

func keys(rows map[string]map[string]any) []string {
	names := make([]string, 0, len(rows))
	for name := range rows {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func wantKeys(t *testing.T, what string, rows map[string]map[string]any, want ...string) {
	t.Helper()
	if got := keys(rows); !slices.Equal(got, want) {
		t.Fatalf("%s: got %v, want %v", what, got, want)
	}
}

func wantValues(t *testing.T, name string, row map[string]any, want map[string]any) {
	t.Helper()
	if row == nil {
		t.Fatalf("%s: no such row", name)
	}
	for column, value := range want {
		got := row[column]
		equal := reflect.DeepEqual(got, value)
		if !equal {
			t.Errorf("%s: %s = %v (%T), want %v (%T)", name, column, got, got, value, value)
		}
	}
}

func TestTenderCountsInThePeriodOfEachOfItsContracts(t *testing.T) {
	t.Parallel()
	var s scene

	// Three tenders with a contract in March; an amendment of each in May
	// counts the tender in May as well.
	for _, contract := range s.tenders(1, 3, "A", "B") {
		contract.TrdBuyNumberAnno = fmt.Sprintf("N-%d", contract.GetTrdBuyId())
		contract.FaktTradeName = "Открытый конкурс"
		amendment := s.contract(contract.GetTrdBuyId(), "A")
		amendment.RootId, amendment.ParentId = contract.GetId(), contract.GetId()
		amendment.Crdate = day(2025, time.May, 2)
		amendment.FaktTradeName = "Из одного источника"
	}
	// 31 January 20:00 UTC is already 1 February in Almaty.
	for _, contract := range s.tenders(11, 3, "A", "B") {
		contract.Crdate = timestamppb.New(time.Date(2025, time.January, 31, 20, 0, 0, 0, time.UTC))
	}
	// A contract without a creation date counts in month 0.
	for _, contract := range s.tenders(21, 3, "A", "B") {
		contract.Crdate = nil
	}
	// The year is the financial year of the contract, not the year it was
	// created in.
	for _, contract := range s.tenders(31, 3, "A", "B") {
		contract.Crdate = day(2024, time.December, 10)
	}
	// Years before 2016 and after the last computed year are left out.
	for _, contract := range s.tenders(41, 3, "A", "B") {
		contract.FinYear = 2015
	}
	for _, contract := range s.tenders(51, 3, "A", "B") {
		contract.FinYear = 2026
	}
	// A deleted contract places its tender in no period.
	for _, contract := range s.tenders(81, 3, "A", "B") {
		contract.Crdate = day(2025, time.September, 1)
		contract.Deleted = true
	}
	// A supplier that applied twice is one member, and a tender without a
	// contract is in no period.
	for tender := int64(61); tender <= 63; tender++ {
		s.participants(tender, "C", "D", "C")
		s.contract(tender, "C").Crdate = day(2025, time.July, 1)
		s.participants(tender+10, "C", "E")
	}

	got := s.compute(t, 70)

	wantKeys(t, "pairs", got.pairs, "A+B@2025-0", "A+B@2025-12", "A+B@2025-2", "A+B@2025-3", "A+B@2025-5", "C+D@2025-7")
	wantValues(t, "A+B in March", got.pairs["A+B@2025-3"], map[string]any{
		"joint_tender_count": int64(3), "participant_1_total": int64(3), "participant_2_total": int64(3),
		"participant_1_percentage": 100.0, "participant_2_percentage": 100.0, "max_percentage": 100.0,
		"joint_tender_ids":     []int64{1, 2, 3},
		"joint_tender_numbers": []string{"N-1", "N-2", "N-3"},
		"trade_methods":        []string{"Открытый конкурс"},
	})
	wantValues(t, "A+B in May", got.pairs["A+B@2025-5"], map[string]any{
		"joint_tender_ids": []int64{1, 2, 3}, "trade_methods": []string{"Из одного источника"},
	})
	wantValues(t, "C+D", got.pairs["C+D@2025-7"], map[string]any{
		"joint_tender_count": int64(3), "participant_1_total": int64(3), "participant_2_total": int64(3),
	})
}

func TestTenderWithMoreThan200SuppliersIsLeftOut(t *testing.T) {
	t.Parallel()
	var s scene

	// crowd adds a tender of A and B, or X and Z, among other suppliers that
	// apply to no other tender.
	crowd := func(tender int64, first, second string, others int) {
		bins := []string{first, second}
		for i := range others {
			bins = append(bins, fmt.Sprintf("T%d-%03d", tender, i))
		}
		s.tenders(tender, 1, bins...)
	}
	for tender := int64(1); tender <= 3; tender++ {
		// Exactly 200 suppliers: the tenders count.
		crowd(tender, "A", "B", 198)
		// 201 suppliers: the tenders count neither as joint tenders nor
		// towards the totals of their suppliers.
		crowd(tender+10, "X", "Z", 199)
	}
	s.tenders(21, 3, "X", "Y")

	got := s.compute(t, 70)

	wantKeys(t, "pairs", got.pairs, "A+B@2025-3", "X+Y@2025-3")
	wantValues(t, "A+B", got.pairs["A+B@2025-3"], map[string]any{"joint_tender_count": int64(3)})
	wantValues(t, "X+Y", got.pairs["X+Y@2025-3"], map[string]any{
		"joint_tender_count": int64(3), "participant_1_total": int64(3), "participant_1_percentage": 100.0,
	})
}

func TestPairNeedsThreeJointTenders(t *testing.T) {
	t.Parallel()
	var s scene
	s.tenders(1, 2, "A", "B")
	s.tenders(11, 3, "C", "D")

	got := s.compute(t, 70)

	wantKeys(t, "pairs", got.pairs, "C+D@2025-3")
}

func TestPairNeedsTheShareOfEitherSupplierToReachTheThreshold(t *testing.T) {
	t.Parallel()
	var s scene

	// 7 of A's 10 tenders, exactly 70.0%; 7 of B's 20.
	s.tenders(1, 7, "A", "B")
	s.tenders(11, 3, "A")
	s.tenders(21, 13, "B")
	// 9 of 13 for both, 69.2%.
	s.tenders(41, 9, "C", "D")
	s.tenders(51, 4, "C")
	s.tenders(61, 4, "D")

	got := s.compute(t, 70)

	wantKeys(t, "pairs", got.pairs, "A+B@2025-3")
	wantValues(t, "A+B", got.pairs["A+B@2025-3"], map[string]any{
		"joint_tender_count": int64(7), "participant_1_total": int64(10), "participant_2_total": int64(20),
		"participant_1_percentage": 70.0, "participant_2_percentage": 35.0, "max_percentage": 70.0,
	})
}

func TestShareIsRoundedHalfUpToOneDecimalBeforeItIsCompared(t *testing.T) {
	t.Parallel()
	var s scene

	// 11 of 16 is 68.75%, published as 68.8; 11 of 20 is 55.0%.
	s.tenders(1, 11, "A", "B")
	s.tenders(21, 5, "A")
	s.tenders(31, 9, "B")
	// 13 of 19 is 68.42%, published as 68.4.
	s.tenders(41, 13, "C", "D")
	s.tenders(61, 6, "C")
	s.tenders(71, 6, "D")

	got := s.compute(t, 68.8)

	wantKeys(t, "pairs", got.pairs, "A+B@2025-3")
	wantValues(t, "A+B", got.pairs["A+B@2025-3"], map[string]any{
		"participant_1_percentage": 68.8, "participant_2_percentage": 55.0, "max_percentage": 68.8,
	})
}

func TestPairRegionIsWhereMostJointTendersHaveContracts(t *testing.T) {
	t.Parallel()
	var s scene

	regions := func(first int64, bins []string, perTender ...[]int32) {
		for i, tenderRegions := range perTender {
			tender := first + int64(i)
			s.participants(tender, bins...)
			for _, region := range tenderRegions {
				s.contract(tender, bins[0]).RegionId = region
			}
		}
	}
	regions(1, []string{"A", "B"}, []int32{5}, []int32{5}, []int32{3})
	// Every region once: the lowest identifier.
	regions(11, []string{"C", "D"}, []int32{7}, []int32{4}, []int32{9})
	// A tender counts once for each region of its contracts, however many
	// contracts it has there: regions 2 and 8 both count twice.
	regions(21, []string{"E", "F"}, []int32{2, 8}, []int32{8, 8, 8}, []int32{2})

	got := s.compute(t, 70)

	wantValues(t, "A+B", got.pairs["A+B@2025-3"], map[string]any{"region_id": int64(5)})
	wantValues(t, "C+D", got.pairs["C+D@2025-3"], map[string]any{"region_id": int64(4)})
	wantValues(t, "E+F", got.pairs["E+F@2025-3"], map[string]any{"region_id": int64(2)})
}

func TestTripleIsThreeSuppliersOfThreeJointTendersWithOneReachingTheThreshold(t *testing.T) {
	t.Parallel()
	var s scene

	// Three joint tenders. The region of a triple counts each tender once,
	// for the region most of its contracts are in: tender 1 is of region 6
	// although it has a contract in region 2. For the pairs it counts for
	// both regions, which ties 2 and 6.
	for i, tenderRegions := range [][]int32{{6, 6, 2}, {6}, {2}} {
		tender := int64(1 + i)
		s.participants(tender, "A", "B", "C")
		for _, region := range tenderRegions {
			s.contract(tender, "A").RegionId = region
		}
	}
	// Only two joint tenders of all three: D, E and F are pairs, not a triple.
	s.tenders(11, 2, "D", "E", "F")
	s.tenders(21, 1, "D", "E")
	s.tenders(31, 1, "D", "F")
	s.tenders(41, 1, "E", "F")
	// Three joint tenders, but they are a small part of what each of the
	// three does.
	s.tenders(51, 3, "G", "H", "I")
	s.tenders(61, 7, "G")
	s.tenders(71, 7, "H")
	s.tenders(81, 7, "I")
	// One member reaching the threshold is enough: all of J's tenders, a
	// tenth of K's and L's.
	s.tenders(101, 3, "J", "K", "L")
	s.tenders(111, 27, "K")
	s.tenders(141, 27, "L")

	got := s.compute(t, 70)

	wantKeys(t, "triples", got.triples, "A+B+C@2025-3", "J+K+L@2025-3")
	wantValues(t, "A+B+C", got.triples["A+B+C@2025-3"], map[string]any{
		"joint_tender_count": int64(3), "region_id": int64(6), "joint_tender_ids": []int64{1, 2, 3},
		"participant_1_total": int64(3), "participant_2_total": int64(3), "participant_3_total": int64(3),
		"participant_3_percentage": 100.0, "max_percentage": 100.0,
	})
	wantValues(t, "A+B", got.pairs["A+B@2025-3"], map[string]any{"region_id": int64(2)})
	wantValues(t, "J+K+L", got.triples["J+K+L@2025-3"], map[string]any{
		"joint_tender_count": int64(3), "participant_1_total": int64(3), "participant_2_total": int64(30),
		"participant_1_percentage": 100.0, "participant_2_percentage": 10.0, "participant_3_percentage": 10.0,
		"max_percentage": 100.0,
	})
	wantKeys(t, "pairs", got.pairs,
		"A+B@2025-3", "A+C@2025-3", "B+C@2025-3", "D+E@2025-3", "D+F@2025-3", "E+F@2025-3", "J+K@2025-3", "J+L@2025-3")
}

func TestCollusionGroupIsFiveJointTendersOfTheWindowAtSeventyPercentOfBoth(t *testing.T) {
	t.Parallel()
	var s scene

	// alternate gives the joint tenders two winners, so the rule under test
	// is the only reason a group is missing.
	alternate := func(contracts []*analyticsv1.Contract, other string) {
		for i, contract := range contracts {
			contract.Crdate = day(2025, time.June, 1+i)
			if i%2 == 1 {
				contract.SupplierBin = other
			}
		}
	}
	// Exactly 70% of A's ten tenders and all of B's seven.
	alternate(s.tenders(1, 7, "A", "B"), "B")
	s.tenders(11, 3, "A")
	// Five of eight, 62.5% of C.
	alternate(s.tenders(21, 5, "C", "D"), "D")
	s.tenders(31, 3, "C")
	// Four joint tenders.
	alternate(s.tenders(41, 4, "E", "F"), "F")
	// Five joint tenders, but two of them outside the window: before
	// January 2025 and from January 2026 on, in Almaty.
	outside := s.tenders(51, 5, "G", "H")
	alternate(outside, "H")
	outside[0].Crdate = timestamppb.New(time.Date(2024, time.December, 31, 18, 59, 0, 0, time.UTC))
	outside[1].Crdate = timestamppb.New(time.Date(2025, time.December, 31, 19, 0, 0, 0, time.UTC))
	outside[1].FinYear = 2025
	// The first and the last instant of the window.
	edges := s.tenders(61, 5, "I", "J")
	alternate(edges, "J")
	edges[0].Crdate = timestamppb.New(time.Date(2024, time.December, 31, 19, 0, 0, 0, time.UTC))
	edges[1].Crdate = timestamppb.New(time.Date(2025, time.December, 31, 18, 59, 59, 0, time.UTC))
	// An amendment in the window does not put a tender in it.
	late := s.tenders(71, 5, "K", "L")
	alternate(late, "L")
	late[0].Crdate = day(2024, time.November, 5)
	amendment := s.contract(71, "K")
	amendment.RootId, amendment.ParentId = late[0].GetId(), late[0].GetId()
	// Always the same winner: one supplier that wins is not a group.
	for i, contract := range s.tenders(81, 5, "M", "N") {
		contract.Crdate = day(2025, time.June, 1+i)
	}

	got := s.compute(t, 70)

	wantKeys(t, "collusion", got.collusion, "A+B", "I+J")
	almaty := time.FixedZone("Asia/Almaty", 5*60*60)
	wantValues(t, "A+B", got.collusion["A+B"], map[string]any{
		"participant_count": int64(2), "participant_bin_3": "",
		"joint_tender_count": int64(7), "participant_1_total": int64(10), "participant_2_total": int64(7),
		"participant_1_percentage": 0.7, "participant_2_percentage": 1.0,
		"participant_3_total": nil, "participant_3_percentage": nil,
		"joint_tender_ids": []int64{1, 2, 3, 4, 5, 6, 7},
	})
	for column, want := range map[string]time.Time{
		"period_from":   time.Date(2025, time.January, 1, 0, 0, 0, 0, almaty),
		"period_before": time.Date(2026, time.January, 1, 0, 0, 0, 0, almaty),
	} {
		if got, _ := got.collusion["A+B"][column].(time.Time); !got.Equal(want) {
			t.Errorf("%s = %v, want %v", column, got, want)
		}
	}
}

func TestCollusionEvidenceDescribesWhoWonAndForWhom(t *testing.T) {
	t.Parallel()
	var s scene

	// Six joint tenders in order of date: A, A, B, an outsider, A, B. A
	// switch is counted from A to B twice; the tender nobody of the pair won
	// breaks the chain, so B to A across it is not one.
	winners := []string{"A", "A", "B", "X", "A", "B"}
	customers := []string{"C1", "C1", "C2", "C9", "C1", "C1"}
	for i, contract := range s.tenders(1, 6, "A", "B") {
		// Tender identifiers run against the dates: the order is by date.
		contract.Crdate = day(2025, time.June, 20-i)
		contract.SupplierBin = winners[len(winners)-1-i]
		contract.CustomerBin = customers[len(customers)-1-i]
	}
	// The same customer every time, and a tender two of the pair won: it
	// differs from the tenders either of them won alone.
	for i, contract := range s.tenders(11, 5, "C", "D") {
		contract.Crdate = day(2025, time.July, 1+i)
	}
	s.contract(13, "D").Crdate = day(2025, time.July, 3)
	// A deleted contract was won by nobody and for nobody.
	deleted := s.contract(12, "D")
	deleted.Crdate, deleted.CustomerBin, deleted.Deleted = day(2025, time.July, 2), "C8", true
	// On the same date the order is by tender identifier.
	for i, contract := range s.tenders(21, 5, "E", "F") {
		contract.Crdate = day(2025, time.August, 1)
		contract.SupplierBin = []string{"E", "F", "E", "F", "E"}[i]
	}

	got := s.compute(t, 70)

	wantKeys(t, "collusion", got.collusion, "A+B", "C+D", "E+F")
	wantValues(t, "A+B", got.collusion["A+B"], map[string]any{
		"distinct_winner_count": int64(2), "winner_switch_count": int64(2),
		"distinct_customer_count": int64(2), "single_customer": false,
	})
	wantValues(t, "C+D", got.collusion["C+D"], map[string]any{
		"distinct_winner_count": int64(2), "winner_switch_count": int64(2),
		"distinct_customer_count": int64(1), "single_customer": true,
	})
	wantValues(t, "E+F", got.collusion["E+F"], map[string]any{"winner_switch_count": int64(4)})

	// Pairs carry the evidence of their group in every period.
	wantValues(t, "A+B in June", got.pairs["A+B@2025-6"], map[string]any{
		"collusion_distinct_winner_count": int64(2), "collusion_winner_switch_count": int64(2),
		"collusion_distinct_customer_count": int64(2), "collusion_single_customer": false,
	})
}

func TestCollusionMarketIsTheRegionAndFamilyWithMostJointTenders(t *testing.T) {
	t.Parallel()
	var s scene

	joint := s.tenders(1, 6, "A", "B")
	for i, contract := range joint {
		contract.Crdate = day(2025, time.June, 1+i)
		if i%2 == 1 {
			contract.SupplierBin = "B"
		}
	}
	// Three tenders buy family 4520 in region 1, two buy 3310 there, and one
	// buys 4520 in region 2. A tender's region is the greatest region of its
	// root contracts in the window.
	for i, code := range []string{"452011.100.000001", "452012.200.000002", "4520", "331011.000.000000", "331012.000.000000", "452011.100.000001"} {
		s.plan(joint[i], code)
	}
	s.contract(6, "A").RegionId = 2
	// Planned items without a code describe no family, and neither do
	// withdrawn ones.
	s.plan(joint[0], "")
	for _, contract := range joint {
		s.plan(contract, "888811.000.000000")
		s.withdrawLastPlan(contract)
	}
	// A deleted contract does not move its tender to another region.
	moved := s.contract(1, "A")
	moved.RegionId, moved.Deleted = 9, true
	// The market: every tender of the window in region 1 buying 4520,
	// whoever applied, and their distinct suppliers.
	s.plan(s.tenders(11, 1, "A", "M")[0], "452099.000.000000")
	// One of them was terminated, which marks its items as deleted.
	terminated := s.tenders(12, 1, "N", "O", "P")[0]
	s.plan(terminated, "452011.100.000001")
	s.withdrawLastPlan(terminated)
	terminated.RefContractStatusId = 340
	// Another region, another family, and outside the window.
	other := s.tenders(13, 3, "Q", "R")
	other[0].RegionId = 3
	s.plan(other[0], "452011.100.000001")
	s.plan(other[1], "999911.100.000001")
	other[2].Crdate = day(2024, time.June, 1)
	s.plan(other[2], "452011.100.000001")

	// A pair whose tenders have no planned items has no market.
	for i, contract := range s.tenders(21, 5, "S", "T") {
		contract.Crdate = day(2025, time.June, 1+i)
		if i%2 == 1 {
			contract.SupplierBin = "T"
		}
	}
	// Two families tie in one region: the lowest family.
	for i, contract := range s.tenders(31, 6, "U", "V") {
		contract.Crdate = day(2025, time.June, 1+i)
		if i%2 == 1 {
			contract.SupplierBin = "V"
		}
		s.plan(contract, []string{"7777", "2222", "7777", "2222", "7777", "2222"}[i])
	}

	got := s.compute(t, 70)

	wantValues(t, "A+B", got.collusion["A+B"], map[string]any{
		"market_region_id": int64(1), "market_enstru_family": "4520",
		"market_tender_count": int64(5), "market_supplier_count": int64(6),
	})
	wantValues(t, "S+T", got.collusion["S+T"], map[string]any{
		"market_region_id": nil, "market_enstru_family": nil, "market_tender_count": nil, "market_supplier_count": nil,
	})
	wantValues(t, "U+V", got.collusion["U+V"], map[string]any{
		"market_enstru_family": "2222", "market_tender_count": int64(3), "market_supplier_count": int64(2),
	})
}

func TestCollusionTripleNeedsItsThreePairsAndSeventyPercentOfAllThree(t *testing.T) {
	t.Parallel()
	var s scene

	rotate := func(contracts []*analyticsv1.Contract, winners ...string) {
		for i, contract := range contracts {
			contract.Crdate = day(2025, time.June, 1+i)
			contract.SupplierBin = winners[i%len(winners)]
		}
	}
	rotate(s.tenders(1, 5, "A", "B", "C"), "A", "B", "C")
	// The three pairs pass, each with its own tenders too, but only four
	// tenders have all three.
	rotate(s.tenders(11, 4, "D", "E", "F"), "D", "E", "F")
	rotate(s.tenders(21, 1, "D", "E"), "D")
	rotate(s.tenders(31, 1, "D", "F"), "F")
	rotate(s.tenders(41, 1, "E", "F"), "E")

	got := s.compute(t, 70)

	wantKeys(t, "collusion", got.collusion, "A+B", "A+B+C", "A+C", "B+C", "D+E", "D+F", "E+F")
	wantValues(t, "A+B+C", got.collusion["A+B+C"], map[string]any{
		"participant_count": int64(3), "joint_tender_count": int64(5),
		"participant_3_total": int64(5), "participant_3_percentage": 1.0,
		"distinct_winner_count": int64(3), "winner_switch_count": int64(4),
	})
	wantValues(t, "A+B+C in June", got.triples["A+B+C@2025-6"], map[string]any{
		"collusion_distinct_winner_count": int64(3), "collusion_winner_switch_count": int64(4),
	})
}

func TestStepReplacesItsPreviousOutput(t *testing.T) {
	t.Parallel()
	var s scene
	s.tenders(1, 3, "A", "B", "C")
	params := map[string]float64{
		jointbidders.ParamThreshold: 70, jointbidders.ParamThroughYear: 2025, jointbidders.ParamThroughMonth: 12,
	}

	built := modtest.Run(t, s.fixtures,
		modtest.Step{Module: jointbidders.Module, Params: params},
		modtest.Step{Module: jointbidders.Module, Params: params})

	if rows := built.Rows(t, jointbidders.Module.Tables[0]); len(rows) != 3 {
		t.Errorf("%d pairs after computing twice, want 3", len(rows))
	}
	if rows := built.Rows(t, jointbidders.Module.Tables[1]); len(rows) != 1 {
		t.Errorf("%d triples after computing twice, want 1", len(rows))
	}
}

// A pair or a triple is read by the region of most of its joint tenders. A
// caller of that region must not learn of a joint tender whose contracts are
// all of other regions.
func TestARestrictedCallerDoesNotFindARowByATenderOfAnotherRegion(t *testing.T) {
	t.Parallel()
	var s scene
	contracts := s.tenders(10, 3, "A", "B", "C")
	for i, contract := range contracts {
		contract.TrdBuyNumberAnno, contract.FaktTradeName = fmt.Sprintf("OWN-%d", i), "Открытый конкурс"
	}
	contracts[2].RegionId, contracts[2].TrdBuyNumberAnno, contracts[2].FaktTradeName = 2, "HIDDEN-1", "Аукцион"

	built := modtest.Run(t, s.fixtures, modtest.Step{Module: jointbidders.Module, Params: map[string]float64{
		jointbidders.ParamThreshold: 70, jointbidders.ParamThroughYear: 2025, jointbidders.ParamThroughMonth: 12,
	}})
	for _, table := range jointbidders.Module.Tables[:2] {
		for _, test := range []struct {
			column      string
			op          query.Operator
			own, hidden any
		}{
			{"joint_tender_ids", query.StartsWith, "10", "12"},
			{"joint_tender_numbers", query.StartsWith, "own", "hidden"},
			{"trade_methods", query.HasAny, "Открытый конкурс", "Аукцион"},
		} {
			if !built.Found(t, table, 1, query.Condition{Column: test.column, Op: test.op, Values: []any{test.own}}) {
				t.Errorf("%s.%s: the caller's own tender does not find the row", table.Name, test.column)
			}
			if built.Found(t, table, 1, query.Condition{Column: test.column, Op: test.op, Values: []any{test.hidden}}) {
				t.Errorf("%s.%s: a tender of another region finds the row", table.Name, test.column)
			}
		}
	}
}
