package suspiciouscontracts_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/contractsumincrease"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/directawardconcentration"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/jointbidders"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/multisupplierfragmentation"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/paymentwithoutact"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/repeatedneed"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/sharedsuppliercontacts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/superdumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/suspiciouscontracts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// productionParams are the stored weights and the review bands of production.
var productionParams = map[string]float64{
	suspiciouscontracts.ParamWeightLowCompetition:          0.25,
	suspiciouscontracts.ParamWeightFragmentationRisk:       0.2,
	suspiciouscontracts.ParamWeightLinkConcentration:       0.2,
	suspiciouscontracts.ParamWeightDumpingEarlySumIncrease: 0.15,
	suspiciouscontracts.ParamThresholdHigh:                 80,
	suspiciouscontracts.ParamThresholdMedium:               60,
}

// requirements are the modules the score reads, with thresholds under which
// the fixtures below produce a super-dumping contract and a sum increase and
// nothing else.
var requirements = []modtest.Step{
	{Module: superdumping.Module, Params: map[string]float64{"sum_threshold": 100_000, "percentage_threshold": 20}},
	{Module: contractsumincrease.Module, Params: map[string]float64{"sum_threshold": 100_000, "percentage_threshold": 15}},
	{Module: directawardconcentration.Module},
	{Module: repeatedneed.Module},
	{Module: multisupplierfragmentation.Module, Params: map[string]float64{
		"contract_fragmentation_min_sum": 0, "contract_fragmentation_max_sum": 3_000_000,
	}},
	{Module: paymentwithoutact.Module, Params: map[string]float64{
		"min_cell_contracts": 1000, "act_coverage_threshold": 0.8, "minimum_contract_sum": 10_000_000,
		"early_payment_days": 30, "paid_share_threshold": 0.8,
	}},
	{Module: sharedsuppliercontacts.Module},
	{Module: jointbidders.Module, Params: map[string]float64{
		jointbidders.ParamThreshold: 70, jointbidders.ParamThroughYear: 2025, jointbidders.ParamThroughMonth: 12,
	}},
}

// created is when fixture contracts are created: noon in Almaty.
var created = time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC)

const (
	competitive = "Открытый конкурс"
	direct      = "Из одного источника путем прямого заключения договора"
	day         = 24 * time.Hour
)

func stamp(at time.Time) *timestamppb.Timestamp { return timestamppb.New(at) }

// scene collects the facts of a test and the signals other indicators would
// have reported for them.
type scene struct {
	fixtures modtest.Fixtures
	last     int64
	// signals are INSERT statements into tables of required modules.
	signals []string
}

// root adds a root contract in a status that is scored. It is a direct award
// without a tender, between a customer and a supplier of its own, and not of
// the ordinary contract type, so that the shares of relationship
// concentration leave it out. No factor has a value until a test gives it one.
func (s *scene) root(change func(*analyticsv1.Contract)) *analyticsv1.Contract {
	s.last++
	id := s.last
	contract := &analyticsv1.Contract{
		Id: id, RootId: id, LastUpdateDate: stamp(created.Add(day)), Crdate: stamp(created),
		ContractSum: 500_000, FinYear: 2025, RegionId: 7, RefContractStatusId: 190,
		RefContractYearTypeId: 1, RefContractTypeId: 2,
		CustomerBin: fmt.Sprintf("C%d", id), SupplierBin: fmt.Sprintf("S%d", id),
		FaktTradeName: direct,
	}
	if change != nil {
		change(contract)
	}
	s.fixtures.Contracts = append(s.fixtures.Contracts, &analyticsv1.ContractSnapshot{Contract: contract})
	return contract
}

// amendment adds a later record to the chain of a root contract.
func (s *scene) amendment(root, parent *analyticsv1.Contract, sum float64, at time.Time) *analyticsv1.Contract {
	return s.root(func(c *analyticsv1.Contract) {
		c.RootId, c.ParentId = root.GetId(), parent.GetId()
		c.CustomerBin, c.SupplierBin = root.GetCustomerBin(), root.GetSupplierBin()
		c.ContractSum = sum
		c.Crdate = stamp(at)
	})
}

// tender registers a tender with the given number of bidders of its own and
// returns a change that puts a contract into it under a competitive method.
func (s *scene) tender(bidders int) func(*analyticsv1.Contract) {
	trdBuyID := int64(9000 + len(s.fixtures.Tenders))
	snapshot := &analyticsv1.TenderSnapshot{TrdBuyId: trdBuyID}
	for i := range bidders {
		snapshot.Participants = append(snapshot.Participants, &analyticsv1.TenderParticipant{
			Id: trdBuyID*100 + int64(i), SupplierBin: fmt.Sprintf("B%d-%d", trdBuyID, i),
		})
	}
	s.fixtures.Tenders = append(s.fixtures.Tenders, snapshot)
	return func(c *analyticsv1.Contract) {
		c.TrdBuyId = trdBuyID
		c.FaktTradeName = competitive
	}
}

// counted makes a contract one of the ordinary type, which the shares of
// relationship concentration count.
func counted(c *analyticsv1.Contract) { c.RefContractTypeId = 1 }

// repeated adds further root contracts of the same type between the parties
// of a contract.
func (s *scene) repeated(of *analyticsv1.Contract, count int) {
	for range count {
		s.root(func(c *analyticsv1.Contract) {
			c.CustomerBin, c.SupplierBin = of.GetCustomerBin(), of.GetSupplierBin()
			c.RefContractTypeId = of.GetRefContractTypeId()
		})
	}
}

// discounted adds a root contract signed 20 percent below its plan whose sum
// an amendment raises by 15 percent after the given time.
func (s *scene) discounted(raisedAfter time.Duration, change func(root, amendment *analyticsv1.Contract)) *analyticsv1.Contract {
	root := s.root(func(c *analyticsv1.Contract) { c.ContractSum = 800_000 })
	snapshot := s.fixtures.Contracts[len(s.fixtures.Contracts)-1]
	snapshot.Plans = []*analyticsv1.ContractPlan{{Id: root.GetId(), Amount: 1_000_000, IsActive: true}}
	amendment := s.amendment(root, root, 920_000, created.Add(raisedAfter))
	if change != nil {
		change(root, amendment)
	}
	return root
}

func (s *scene) signal(format string, args ...any) {
	s.signals = append(s.signals, fmt.Sprintf(format, args...))
}

// scored is one row of the score table.
type scored struct {
	row map[string]any
}

type factor struct {
	Factor       string  `json:"factor"`
	Weight       float64 `json:"weight"`
	Value        int     `json:"value"`
	Contribution float64 `json:"contribution"`
	Available    bool    `json:"available"`
}

func (r scored) score() int64 {
	score, _ := r.row["score"].(int64)
	return score
}

func (r scored) level() string {
	level, _ := r.row["risk_level"].(string)
	return level
}

func (r scored) reasons() []string {
	reasons, _ := r.row["top_reasons"].([]string)
	return reasons
}

type detail struct {
	Code         string             `json:"code"`
	Numbers      map[string]float64 `json:"numbers"`
	ContactTypes []string           `json:"contact_types"`
}

// details returns the reasons without their wording.
func (r scored) details(t *testing.T) []detail {
	t.Helper()
	text, _ := r.row["reason_details"].(string)
	var details []detail
	if err := json.Unmarshal([]byte(text), &details); err != nil {
		t.Fatalf("reason details %q: %v", text, err)
	}
	if len(details) != len(r.reasons()) {
		t.Fatalf("%d reason details %+v for the reasons %q", len(details), details, r.reasons())
	}
	return details
}

func (r scored) breakdown(t *testing.T) []factor {
	t.Helper()
	text, _ := r.row["factor_breakdown"].(string)
	var factors []factor
	if err := json.Unmarshal([]byte(text), &factors); err != nil {
		t.Fatalf("factor breakdown %q: %v", text, err)
	}
	return factors
}

// factor returns the named entry of the breakdown.
func (r scored) factor(t *testing.T, name string) factor {
	t.Helper()
	for _, entry := range r.breakdown(t) {
		if entry.Factor == name {
			return entry
		}
	}
	t.Fatalf("contract %v has no factor %s", r.row["id"], name)
	return factor{}
}

// scores is a build of a scene whose score can be computed again with other
// parameters.
type scores struct {
	built *modtest.Built
}

func (s *scene) build(t *testing.T) scores {
	t.Helper()
	built := modtest.Run(t, s.fixtures, requirements...)
	for _, statement := range s.signals {
		if err := built.DB.Exec(context.Background(), built.DB.Render(statement, built.BuildID)); err != nil {
			t.Fatalf("insert signal: %v", err)
		}
	}
	return scores{built: built}
}

// with computes the score with production parameters changed as given and
// returns its rows by contract.
func (s scores) with(t *testing.T, changes map[string]float64) map[int64]scored {
	t.Helper()
	params := maps.Clone(productionParams)
	maps.Copy(params, changes)
	if _, err := suspiciouscontracts.Module.Compute(context.Background(), s.built.DB, s.built.BuildID, params); err != nil {
		t.Fatalf("compute: %v", err)
	}
	byID := make(map[int64]scored)
	for _, row := range s.built.Rows(t, suspiciouscontracts.Module.Tables[0]) {
		id, _ := row["id"].(int64)
		byID[id] = scored{row: row}
	}
	return byID
}

func (s *scene) compute(t *testing.T) map[int64]scored {
	t.Helper()
	return s.build(t).with(t, nil)
}

func TestScoresLiveRootContractsInPreventiveStatuses(t *testing.T) {
	var s scene
	want := map[int64]bool{}
	for _, status := range []int64{190, 290, 310, 345, 450, 455} {
		want[s.root(func(c *analyticsv1.Contract) { c.RefContractStatusId = status }).GetId()] = true
	}
	for _, status := range []int64{330, 340, 375, 390, 456, 460, 110, 0} {
		s.root(func(c *analyticsv1.Contract) { c.RefContractStatusId = status })
	}
	root := s.root(nil)
	want[root.GetId()] = true
	s.amendment(root, root, 500_000, created.Add(day))
	s.root(func(c *analyticsv1.Contract) { c.Deleted = true })
	// A record that names itself as root but amends another is not a root.
	s.root(func(c *analyticsv1.Contract) { c.ParentId = root.GetId() })

	got := s.compute(t)

	if ids := slices.Sorted(maps.Keys(got)); !slices.Equal(ids, slices.Sorted(maps.Keys(want))) {
		t.Fatalf("scored contracts %v, want %v", ids, slices.Sorted(maps.Keys(want)))
	}
}

func TestLowCompetitionCountsDistinctBiddersOfCompetitiveTenders(t *testing.T) {
	var s scene
	type expectation struct {
		name      string
		value     int
		available bool
		bidders   int64
	}
	want := map[int64]expectation{}
	add := func(name string, value int, available bool, bidders int64, change func(*analyticsv1.Contract)) {
		want[s.root(change).GetId()] = expectation{name: name, value: value, available: available, bidders: bidders}
	}
	add("one bidder", 100, true, 1, s.tender(1))
	add("two bidders", 70, true, 2, s.tender(2))
	add("three bidders", 40, true, 3, s.tender(3))
	add("four bidders", 0, true, 4, s.tender(4))
	add("no captured bidder", 0, false, 0, s.tender(0))
	add("no tender", 0, false, 0, func(c *analyticsv1.Contract) { c.FaktTradeName = competitive })

	inTender := s.tender(1)
	add("method without competition", 0, false, 0, func(c *analyticsv1.Contract) {
		inTender(c)
		c.FaktTradeName = direct
	})

	// The same supplier applying twice is one bidder, and an application
	// without a BIN is none.
	inTender = s.tender(2)
	twice := s.fixtures.Tenders[len(s.fixtures.Tenders)-1]
	twice.Participants[1].SupplierBin = twice.Participants[0].GetSupplierBin()
	twice.Participants = append(twice.Participants, &analyticsv1.TenderParticipant{Id: 1})
	add("repeated and unnamed applications", 100, true, 1, inTender)

	got := s.compute(t)

	for id, expected := range want {
		entry := got[id].factor(t, "low_competition")
		if entry.Value != expected.value || entry.Available != expected.available {
			t.Errorf("%s: value %d available %v, want %d %v",
				expected.name, entry.Value, entry.Available, expected.value, expected.available)
		}
		if count := got[id].row["participant_count"]; count != expected.bidders {
			t.Errorf("%s: participant_count %v, want %d", expected.name, count, expected.bidders)
		}
	}
}

func TestRecurrenceCountsOtherLiveRootContractsOfThePairInTheYear(t *testing.T) {
	var s scene
	type expectation struct {
		name      string
		siblings  int64
		value     int
		available bool
	}
	want := map[int64]expectation{}
	for total, value := range map[int]int{1: 0, 2: 0, 3: 40, 4: 70, 5: 70, 6: 100, 7: 100} {
		first := s.root(nil)
		s.repeated(first, total-1)
		want[first.GetId()] = expectation{
			name: fmt.Sprintf("%d contracts", total), siblings: int64(total - 1), value: value, available: true,
		}
	}

	// Three contracts would count. Of these only one other does: the rest
	// are deleted, an amendment, of another year, or of another supplier.
	mixed := s.root(nil)
	sameParties := func(c *analyticsv1.Contract) {
		c.CustomerBin, c.SupplierBin = mixed.GetCustomerBin(), mixed.GetSupplierBin()
	}
	s.root(func(c *analyticsv1.Contract) { sameParties(c); c.RefContractStatusId = 390 })
	s.root(func(c *analyticsv1.Contract) { sameParties(c); c.Deleted = true })
	s.root(func(c *analyticsv1.Contract) { sameParties(c); c.FinYear = 2024; c.RefContractStatusId = 390 })
	s.root(func(c *analyticsv1.Contract) { sameParties(c); c.SupplierBin = "OTHER"; c.RefContractStatusId = 390 })
	s.amendment(mixed, mixed, 500_000, created.Add(day))
	want[mixed.GetId()] = expectation{name: "only live roots of the pair and year", siblings: 1, available: true}

	unnamed := s.root(func(c *analyticsv1.Contract) { c.SupplierBin = "" })
	want[unnamed.GetId()] = expectation{name: "unknown supplier", siblings: -1}

	got := s.compute(t)

	for id, expected := range want {
		entry := got[id].factor(t, "fragmentation_risk")
		if entry.Value != expected.value || entry.Available != expected.available {
			t.Errorf("%s: value %d available %v, want %d %v",
				expected.name, entry.Value, entry.Available, expected.value, expected.available)
		}
		if siblings := got[id].row["siblings_count"]; siblings != expected.siblings {
			t.Errorf("%s: siblings_count %v, want %d", expected.name, siblings, expected.siblings)
		}
	}
}

// shared adds a counted root contract whose customer and supplier each have
// total counted contracts in the year, joint of them with each other, so that
// both shares are joint/total.
func (s *scene) shared(joint, total int) *analyticsv1.Contract {
	pair := s.root(counted)
	s.repeated(pair, joint-1)
	for range total - joint {
		s.root(func(c *analyticsv1.Contract) { counted(c); c.CustomerBin = pair.GetCustomerBin() })
		s.root(func(c *analyticsv1.Contract) { counted(c); c.SupplierBin = pair.GetSupplierBin() })
	}
	return pair
}

// The bands are 40, 60, and 80 percent of the greater share of the pair,
// and each starts at its bound: 2/5, 3/5, and 4/5 are exactly 0.4, 0.6, and
// 0.8 in double precision, as the literals the shares are compared with.
func TestConcentrationBandsAreSharesOfThePair(t *testing.T) {
	var s scene
	type expectation struct {
		name      string
		share     float64
		value     int
		available bool
		reason    string
	}
	want := map[int64]expectation{}
	add := func(name string, root *analyticsv1.Contract, share float64, value int, available bool, reason string) {
		want[root.GetId()] = expectation{name: name, share: share, value: value, available: available, reason: reason}
	}
	for _, band := range []struct {
		joint, total int
		value        int
		reason       string
	}{
		{joint: 1, total: 3, value: 0},
		{joint: 7, total: 18, value: 0},
		{joint: 2, total: 5, value: 40, reason: "40.0%"},
		{joint: 11, total: 19, value: 40, reason: "57.9%"},
		{joint: 3, total: 5, value: 70, reason: "60.0%"},
		{joint: 15, total: 19, value: 70, reason: "78.9%"},
		{joint: 4, total: 5, value: 100, reason: "80.0%"},
		{joint: 3, total: 3, value: 100, reason: "100.0%"},
	} {
		share := float64(band.joint) / float64(band.total)
		add(fmt.Sprintf("share %d/%d", band.joint, band.total), s.shared(band.joint, band.total),
			share, band.value, true, band.reason)
	}

	// The greater share counts: the supplier's three of five, not the
	// customer's three of ten.
	asymmetric := s.shared(3, 5)
	for range 5 {
		s.root(func(c *analyticsv1.Contract) { counted(c); c.CustomerBin = asymmetric.GetCustomerBin() })
	}
	add("greater of the shares", asymmetric, 0.6, 70, true, "60.0%")
	// Deleted contracts neither add to the pair nor dilute its shares.
	withDeleted := s.shared(2, 5)
	for range 3 {
		s.root(func(c *analyticsv1.Contract) {
			counted(c)
			c.CustomerBin, c.SupplierBin, c.Deleted = withDeleted.GetCustomerBin(), withDeleted.GetSupplierBin(), true
		})
	}
	add("deleted contracts of the pair", withDeleted, 0.4, 40, true, "40.0%")
	// A contract of several years is not counted in the shares.
	add("uncounted pair", s.root(func(c *analyticsv1.Contract) {
		counted(c)
		c.RefContractYearTypeId = 2
	}), 0, 0, false, "")
	// Contracts without a supplier or a customer are not a pair with one
	// another, however many they are.
	for name, unnamed := range map[string]func(*analyticsv1.Contract){
		"unknown supplier": func(c *analyticsv1.Contract) { c.CustomerBin, c.SupplierBin = "NAMED", "" },
		"unknown customer": func(c *analyticsv1.Contract) { c.CustomerBin, c.SupplierBin = "", "NAMED" },
		"unknown parties":  func(c *analyticsv1.Contract) { c.CustomerBin, c.SupplierBin = "", "" },
	} {
		for range 2 {
			add(name, s.root(func(c *analyticsv1.Contract) { counted(c); unnamed(c) }), 0, 0, false, "")
		}
	}

	got := s.compute(t)

	for id, expected := range want {
		row := got[id]
		if share := row.row["concentration"]; share != expected.share {
			t.Errorf("%s: concentration %v, want %v", expected.name, share, expected.share)
		}
		entry := row.factor(t, "link_concentration")
		if entry.Value != expected.value || entry.Available != expected.available {
			t.Errorf("%s: value %d available %v, want %d %v",
				expected.name, entry.Value, entry.Available, expected.value, expected.available)
		}
		reason := "Высокая концентрация связки заказчик-поставщик: " + expected.reason
		if shown := slices.Contains(row.reasons(), reason); shown != (expected.reason != "") {
			t.Errorf("%s: reasons %q, want %q among them: %v", expected.name, row.reasons(), reason, expected.reason != "")
		}
	}
}

func TestDiscountThenEarlyGrowthNeedsTheFirstIncreaseWithin120Days(t *testing.T) {
	var s scene
	type expectation struct {
		name   string
		found  bool
		reason string
	}
	want := map[int64]expectation{}
	add := func(name string, found bool, reason string, root *analyticsv1.Contract) {
		want[root.GetId()] = expectation{name: name, found: found, reason: reason}
	}

	add("raised after ten days", true, "Демпинг 20.0%, рост суммы 15.0% через 10 дн.",
		s.discounted(10*day, nil))
	add("raised exactly 120 days later", true, "Демпинг 20.0%, рост суммы 15.0% через 120 дн.",
		s.discounted(120*day, nil))
	add("raised a second after 120 days", false, "", s.discounted(120*day+time.Second, nil))
	add("raised before the contract", false, "", s.discounted(-day, nil))
	add("discount under 20 percent", false, "",
		s.discounted(10*day, func(root, amendment *analyticsv1.Contract) {
			root.ContractSum, amendment.ContractSum = 800_000.01, 930_000
		}))
	add("increase under 15 percent", false, "",
		s.discounted(10*day, func(_, amendment *analyticsv1.Contract) { amendment.ContractSum = 919_999.99 }))

	// The first amendment above the original sum sets the day. The increase
	// is that of the final amendment.
	early := s.discounted(200*day, nil)
	final := s.fixtures.Contracts[len(s.fixtures.Contracts)-1].GetContract()
	final.ParentId = s.amendment(early, early, 800_000.01, created.Add(30*day)).GetId()
	add("first increase early, final one later", true, "Демпинг 20.0%, рост суммы 15.0% через 30 дн.", early)

	// An amendment that does not raise the sum is not an increase.
	late := s.discounted(200*day, nil)
	final = s.fixtures.Contracts[len(s.fixtures.Contracts)-1].GetContract()
	final.ParentId = s.amendment(late, late, 800_000, created.Add(30*day)).GetId()
	add("early amendment without an increase", false, "", late)

	// Neither is one that was deleted.
	withdrawn := s.discounted(200*day, nil)
	s.amendment(withdrawn, withdrawn, 930_000, created.Add(30*day)).Deleted = true
	add("early increase deleted", false, "", withdrawn)

	// 23:30 on 1 March and 00:30 on 3 March in Almaty are 25 hours and two
	// calendar days apart.
	calendar := s.discounted(0, func(root, amendment *analyticsv1.Contract) {
		root.Crdate = stamp(time.Date(2025, 3, 1, 18, 30, 0, 0, time.UTC))
		amendment.Crdate = stamp(time.Date(2025, 3, 2, 19, 30, 0, 0, time.UTC))
	})
	add("days are calendar days in Almaty", true, "Демпинг 20.0%, рост суммы 15.0% через 2 дн.", calendar)

	got := s.compute(t)

	for id, expected := range want {
		entry := got[id].factor(t, "dumping_early_sum_increase")
		wantValue := 0
		if expected.found {
			wantValue = 100
		}
		if entry.Value != wantValue || entry.Available != expected.found {
			t.Errorf("%s: value %d available %v, want %d %v",
				expected.name, entry.Value, entry.Available, wantValue, expected.found)
		}
		if expected.found && !slices.Contains(got[id].reasons(), expected.reason) {
			t.Errorf("%s: reasons %q, want %q among them", expected.name, got[id].reasons(), expected.reason)
		}
	}
}

func TestScoreIsTheWeightedSumOverAllConfiguredWeights(t *testing.T) {
	var s scene
	none := s.root(nil)
	onlyCompetition := s.root(s.tender(1))
	onlyRecurrence := s.root(nil)
	s.repeated(onlyRecurrence, 5)
	// 12.5 and 10 make 22.5, which rounds up.
	half := s.root(s.tender(3))
	s.repeated(half, 2)
	inTender := s.tender(1)
	all := s.discounted(10*day, func(root, _ *analyticsv1.Contract) { inTender(root); counted(root) })
	s.repeated(all, 5)
	// Nothing is known: no tender, no supplier, and not counted in shares.
	unknown := s.root(func(c *analyticsv1.Contract) { c.SupplierBin = ""; c.RefContractYearTypeId = 2 })

	built := s.build(t)
	got := built.with(t, nil)

	for _, expected := range []struct {
		name   string
		id     int64
		score  int64
		level  string
		reason string
	}{
		{"no factor has a value", none.GetId(), 0, "low", "Явные риск-факторы не выявлены"},
		{"a missing factor keeps its weight in the divisor", onlyCompetition.GetId(), 31, "low", "Единственный участник закупки"},
		{"recurrence alone", onlyRecurrence.GetId(), 25, "low", "Повторные договоры заказчика и поставщика: 6 за год"},
		{"a half rounds up", half.GetId(), 23, "low", "Сниженная конкуренция среди участников"},
		{"every factor at its maximum", all.GetId(), 100, "high", "Единственный участник закупки"},
		{"no evidence at all", unknown.GetId(), 0, "unknown", "Недостаточно данных для оценки риска"},
	} {
		row := got[expected.id]
		if row.score() != expected.score || row.level() != expected.level {
			t.Errorf("%s: score %d %s, want %d %s", expected.name, row.score(), row.level(), expected.score, expected.level)
		}
		if reasons := row.reasons(); len(reasons) == 0 || reasons[0] != expected.reason {
			t.Errorf("%s: reasons %q, want %q first", expected.name, reasons, expected.reason)
		}
	}

	wantBreakdown := []factor{
		{Factor: "low_competition", Weight: 0.31, Value: 100, Contribution: 31.25, Available: true},
		{Factor: "price_deviation"},
		{Factor: "fragmentation_risk", Weight: 0.25, Value: 100, Contribution: 25, Available: true},
		{Factor: "link_concentration", Weight: 0.25, Value: 100, Contribution: 25, Available: true},
		{Factor: "dumping_early_sum_increase", Weight: 0.19, Value: 100, Contribution: 18.75, Available: true},
	}
	if breakdown := got[all.GetId()].breakdown(t); !slices.Equal(breakdown, wantBreakdown) {
		t.Errorf("breakdown %+v, want %+v", breakdown, wantBreakdown)
	}
	// Recurrence and concentration contribute equally and keep their order
	// in the breakdown.
	wantReasons := []string{
		"Единственный участник закупки",
		"Повторные договоры заказчика и поставщика: 6 за год",
		"Высокая концентрация связки заказчик-поставщик: 100.0%",
	}
	if reasons := got[all.GetId()].reasons(); !slices.Equal(reasons, wantReasons) {
		t.Errorf("reasons %q, want them by contribution: %q", reasons, wantReasons)
	}
	wantDetails := []detail{
		{Code: "low_competition", Numbers: map[string]float64{"participant_count": 1}},
		{Code: "fragmentation_risk", Numbers: map[string]float64{"contract_count": 6}},
		{Code: "link_concentration", Numbers: map[string]float64{"share": 1}},
	}
	if details := got[all.GetId()].details(t); !reflect.DeepEqual(details, wantDetails) {
		t.Errorf("reason details %+v, want %+v", details, wantDetails)
	}
	for id, code := range map[int64]string{none.GetId(): "no_risk_factors", unknown.GetId(): "insufficient_data"} {
		if details := got[id].details(t); details[0].Code != code {
			t.Errorf("reason details %+v, want the code %s", details, code)
		}
	}
	if entry := got[onlyCompetition.GetId()].factor(t, "dumping_early_sum_increase"); entry.Weight != 0 {
		t.Errorf("unavailable factor: %+v, want no weight", entry)
	}

	// Only the proportions of the weights matter, and a factor without
	// weight leaves the score while its reason stays behind the others.
	got = built.with(t, map[string]float64{
		suspiciouscontracts.ParamWeightLowCompetition:          0,
		suspiciouscontracts.ParamWeightFragmentationRisk:       3,
		suspiciouscontracts.ParamWeightLinkConcentration:       0,
		suspiciouscontracts.ParamWeightDumpingEarlySumIncrease: 1,
	})
	if row := got[all.GetId()]; row.score() != 100 || row.level() != "high" {
		t.Errorf("reweighted: score %d %s, want 100 high", row.score(), row.level())
	}
	if row := got[onlyRecurrence.GetId()]; row.score() != 75 {
		t.Errorf("reweighted recurrence alone: score %d, want 75", row.score())
	}
	if row := got[onlyCompetition.GetId()]; row.score() != 0 || row.level() != "low" {
		t.Errorf("factor without weight: score %d %s, want 0 low", row.score(), row.level())
	}
	wantReasons = []string{
		"Повторные договоры заказчика и поставщика: 6 за год",
		"Демпинг 20.0%, рост суммы 15.0% через 10 дн.",
		"Единственный участник закупки",
	}
	if reasons := got[all.GetId()].reasons(); !slices.Equal(reasons, wantReasons) {
		t.Errorf("reasons %q, want the factor without weight last: %q", reasons, wantReasons)
	}
}

func TestReviewBandsStartAtTheirThresholds(t *testing.T) {
	var s scene
	twentyThree := s.root(s.tender(3))
	s.repeated(twentyThree, 2)
	inTender := s.tender(1)
	seventyFive := s.discounted(10*day, func(root, _ *analyticsv1.Contract) { inTender(root) })
	s.repeated(seventyFive, 5)
	unknown := s.root(func(c *analyticsv1.Contract) { c.SupplierBin = ""; c.RefContractYearTypeId = 2 })
	built := s.build(t)

	for _, bands := range []struct {
		high, medium          float64
		wantHigher, wantLower string
	}{
		{high: 75, medium: 23, wantHigher: "high", wantLower: "medium"},
		{high: 76, medium: 24, wantHigher: "medium", wantLower: "low"},
		{high: 23, medium: 0, wantHigher: "high", wantLower: "high"},
	} {
		got := built.with(t, map[string]float64{
			suspiciouscontracts.ParamThresholdHigh:   bands.high,
			suspiciouscontracts.ParamThresholdMedium: bands.medium,
		})
		if level := got[seventyFive.GetId()].level(); level != bands.wantHigher {
			t.Errorf("bands %v/%v: score 75 is %s, want %s", bands.high, bands.medium, level, bands.wantHigher)
		}
		if level := got[twentyThree.GetId()].level(); level != bands.wantLower {
			t.Errorf("bands %v/%v: score 23 is %s, want %s", bands.high, bands.medium, level, bands.wantLower)
		}
		// Without evidence there is no band, whatever the thresholds.
		if level := got[unknown.GetId()].level(); level != "unknown" {
			t.Errorf("bands %v/%v: contract without evidence is %s, want unknown", bands.high, bands.medium, level)
		}
	}
}

func TestSignalsOfOtherIndicatorsAreContextWithoutWeight(t *testing.T) {
	var s scene
	flagged := s.root(s.tender(4))
	tenderID := flagged.GetTrdBuyId()
	plain := s.root(nil)
	// One bidder, flagged twice: the weighted reason comes first.
	weighted := s.root(s.tender(1))
	// Flagged through its supplier only.
	sameSupplier := s.root(func(c *analyticsv1.Contract) { c.SupplierBin = flagged.GetSupplierBin() })

	// Several rows of one indicator are summarised by the greatest values.
	s.signal(`INSERT INTO ${build}.direct_award_concentration
		(evidence_key, contract_ids, supplier_share, supplier_contract_count) VALUES
		('a', [%[1]d, 999], 0.6125, 3), ('b', [%[1]d], 0.5, 7), ('c', [998], 0.99, 50)`, flagged.GetId())
	s.signal(`INSERT INTO ${build}.repeated_need (evidence_key, contract_ids, contract_count, supplier_count) VALUES
		('a', [%d, %d], 2, 2)`, flagged.GetId(), weighted.GetId())
	s.signal(`INSERT INTO ${build}.multi_supplier_fragmentation
		(evidence_key, contract_ids, contract_count, supplier_count, total_sum) VALUES
		('a', [%d], 5, 4, 1234567.5)`, flagged.GetId())
	s.signal(`INSERT INTO ${build}.payment_without_act (contract_id, paid_share, act_coverage) VALUES
		(%d, 1.12, 0.905), (%d, 0.8, 1)`, flagged.GetId(), weighted.GetId())
	s.signal(`INSERT INTO ${build}.shared_supplier_contacts (evidence_key, supplier_bin, contact_type, group_size) VALUES
		('a', '%[1]s', 'phone', 3), ('b', '%[1]s', 'email', 5), ('c', '%[1]s', 'phone', 2)`, flagged.GetSupplierBin())
	s.signal(`INSERT INTO ${build}.joint_bidders_collusion
		(participant_count, participant_bin_1, participant_bin_2, joint_tender_ids,
		 joint_tender_count, distinct_winner_count, winner_switch_count) VALUES
		(2, 'X', 'Y', [%[1]d, 1], 4, 2, 3), (2, 'X', 'Z', [%[1]d], 6, 1, 0)`, tenderID)

	built := s.build(t)
	got := built.with(t, nil)

	wantFactors := []string{
		"collusive_competition", "direct_award_concentration", "multi_supplier_fragmentation",
		"payment_without_act", "repeated_need", "shared_supplier_contacts",
	}
	row := got[flagged.GetId()]
	if factors, _ := row.row["signal_factors"].([]string); !slices.Equal(factors, wantFactors) {
		t.Errorf("signal_factors %q, want %q", factors, wantFactors)
	}
	breakdown := row.breakdown(t)
	if len(breakdown) != 5+len(wantFactors) {
		t.Fatalf("breakdown has %d factors, want %d", len(breakdown), 5+len(wantFactors))
	}
	for i, name := range wantFactors {
		want := factor{Factor: name, Value: 100, Available: true}
		if breakdown[5+i] != want {
			t.Errorf("breakdown entry %+v, want %+v", breakdown[5+i], want)
		}
	}
	if row.score() != 0 || row.level() != "low" {
		t.Errorf("flagged contract: score %d %s, want 0 low: signals carry no weight", row.score(), row.level())
	}
	wantReasons := []string{
		"Устойчивая группа участников: совместных тендеров 6, победителей 2, смен победителя 3",
		"Концентрация прямых договоров: доля поставщика 61.3%, договоров 7",
		"Дробление между поставщиками: договоров 5, поставщиков 4, сумма 1234568 ₸",
	}
	if reasons := row.reasons(); !slices.Equal(reasons, wantReasons) {
		t.Errorf("reasons %q, want %q", reasons, wantReasons)
	}

	wantDetails := []detail{
		{Code: "collusive_competition", Numbers: map[string]float64{"tender_count": 6, "winner_count": 2, "winner_switch_count": 3}},
		{Code: "direct_award_concentration", Numbers: map[string]float64{"share": 0.6125, "contract_count": 7}},
		{Code: "multi_supplier_fragmentation", Numbers: map[string]float64{"contract_count": 5, "supplier_count": 4, "sum": 1234567.5}},
	}
	if details := row.details(t); !reflect.DeepEqual(details, wantDetails) {
		t.Errorf("reason details %+v, want %+v", details, wantDetails)
	}

	wantReasons = []string{
		"Единственный участник закупки",
		"Оплата без сведений об акте: оплачено 80.0%, покрытие актами в группе 100.0%",
		"Повторная оплата одной потребности: договоров 2, поставщиков 2",
	}
	if reasons := got[weighted.GetId()].reasons(); !slices.Equal(reasons, wantReasons) {
		t.Errorf("weighted contract: reasons %q, want %q", reasons, wantReasons)
	}

	wantReasons = []string{"Общие контакты поставщиков: типы email, phone, группа до 5 поставщиков"}
	if reasons := got[sameSupplier.GetId()].reasons(); !slices.Equal(reasons, wantReasons) {
		t.Errorf("contract of a flagged supplier: reasons %q, want %q", reasons, wantReasons)
	}

	wantDetails = []detail{
		{Code: "low_competition", Numbers: map[string]float64{"participant_count": 1}},
		{Code: "payment_without_act", Numbers: map[string]float64{"share": 0.8, "act_coverage": 1}},
		{Code: "repeated_need", Numbers: map[string]float64{"contract_count": 2, "supplier_count": 2}},
	}
	if details := got[weighted.GetId()].details(t); !reflect.DeepEqual(details, wantDetails) {
		t.Errorf("weighted contract: reason details %+v, want %+v", details, wantDetails)
	}
	wantDetails = []detail{{
		Code: "shared_supplier_contacts", Numbers: map[string]float64{"supplier_count": 5},
		ContactTypes: []string{"email", "phone"},
	}}
	if details := got[sameSupplier.GetId()].details(t); !reflect.DeepEqual(details, wantDetails) {
		t.Errorf("contract of a flagged supplier: reason details %+v, want %+v", details, wantDetails)
	}

	if factors, _ := got[plain.GetId()].row["signal_factors"].([]string); len(factors) != 0 {
		t.Errorf("contract nobody flagged has signals %q", factors)
	}

	// The remaining reasons of the flagged contract, each in the wording
	// readers know.
	all := built.signalReasons(t, flagged.GetId())
	for _, reason := range []string{
		"Оплата без сведений об акте: оплачено 112.0%, покрытие актами в группе 90.5%",
		"Повторная оплата одной потребности: договоров 2, поставщиков 2",
		"Общие контакты поставщиков: типы email, phone, группа до 5 поставщиков",
	} {
		if !slices.Contains(all, reason) {
			t.Errorf("signals of the flagged contract %q lack %q", all, reason)
		}
	}
}

// signalReasons returns the reason of every signal of a contract, including
// those that did not fit the three shown.
func (s scores) signalReasons(t *testing.T, contractID int64) []string {
	t.Helper()
	var reasons []string
	query := s.built.DB.Render(
		"SELECT arrayMap(x -> x.2, signals) FROM ${build}.suspicious_contracts_inputs WHERE id = ?", s.built.BuildID)
	if err := s.built.DB.QueryRow(context.Background(), query, contractID).Scan(&reasons); err != nil {
		t.Fatalf("read signals: %v", err)
	}
	return reasons
}

func TestRowCarriesWhatTheListShows(t *testing.T) {
	var s scene
	inTender := s.tender(2)
	listed := s.root(func(c *analyticsv1.Contract) {
		inTender(c)
		c.ContractNumberSys = "N-17"
		c.TrdBuyNumberAnno = "ANNO-17"
		c.ContractSum = 1234.56
		c.RegionId = 12
		c.RefContractStatusId = 455
	})
	snapshot := s.fixtures.Contracts[len(s.fixtures.Contracts)-1]
	snapshot.Customer = &analyticsv1.Company{Pid: 11, Bin: listed.GetCustomerBin(), NameRu: "Акимат"}
	snapshot.Supplier = &analyticsv1.Company{Pid: 22, Bin: listed.GetSupplierBin(), NameRu: "ТОО Ромашка"}
	// The winner is known as a company and applied under a name. The other
	// bidder is known by its BIN only.
	tender := s.fixtures.Tenders[len(s.fixtures.Tenders)-1]
	tender.Participants[0].SupplierBin = listed.GetSupplierBin()
	tender.Participants[0].SupplierName = "Ромашка"
	tender.Participants[1].SupplierBin = "777"
	// Without a creation date the contract is dated by its last change.
	undated := s.root(func(c *analyticsv1.Contract) { c.Crdate = nil })

	got := s.compute(t)

	row := got[listed.GetId()].row
	for column, want := range map[string]any{
		"id_text":             fmt.Sprint(listed.GetId()),
		"contract_number":     "N-17",
		"trd_buy_id":          listed.GetTrdBuyId(),
		"trd_buy_id_text":     fmt.Sprint(listed.GetTrdBuyId()),
		"trd_buy_number_anno": "ANNO-17",
		"customer_bin":        listed.GetCustomerBin(),
		"customer_name":       "Акимат",
		"customer_pid":        int64(11),
		"supplier_bin":        listed.GetSupplierBin(),
		"supplier_name":       "ТОО Ромашка",
		"supplier_pid":        int64(22),
		"contract_sum":        1234.56,
		"fakt_trade_name":     competitive,
		"status_id":           int64(455),
		"region_id":           int64(12),
		"year":                int64(2025),
		"contract_date":       created,
		"last_update_date":    created.Add(day),
		"algorithm_version":   int64(4),
		"participant_total":   int64(2),
	} {
		got := row[column]
		if at, isTime := got.(time.Time); isTime {
			got = at.UTC()
		}
		if got != want {
			t.Errorf("%s = %v, want %v", column, got, want)
		}
	}
	if bins, _ := row["participant_bins"].([]string); !slices.Equal(bins, []string{"777", listed.GetSupplierBin()}) {
		t.Errorf("participant_bins %q, want them by name: the BIN stands in for a missing name", bins)
	}
	if names, _ := row["participant_names"].([]string); !slices.Equal(names, []string{"777", "Ромашка"}) {
		t.Errorf("participant_names %q", names)
	}
	if pids, _ := row["participant_pids"].([]int64); !slices.Equal(pids, []int64{0, 22}) {
		t.Errorf("participant_pids %v, want 0 for an unknown company", pids)
	}

	if at, _ := got[undated.GetId()].row["contract_date"].(time.Time); !at.Equal(created.Add(day)) {
		t.Errorf("contract_date of an undated contract %v, want its last change %v", at, created.Add(day))
	}
}

func TestHistoryKeepsAChangeOrOneRowAMonth(t *testing.T) {
	var s scene
	s.root(nil)
	s.root(nil)
	scored := s.build(t)
	db, buildID := scored.built.DB, scored.built.BuildID
	history := suspiciouscontracts.Module.Tables[1]

	publish := func(build string, at time.Time) []map[string]any {
		t.Helper()
		ctx := context.Background()
		if build != buildID {
			// Another build of the same scores: a database of its own holding
			// a copy of the computed table.
			statements := []string{
				"CREATE DATABASE IF NOT EXISTS " + db.Render("${build}", build),
				"CREATE OR REPLACE TABLE " + db.Render("${build}", build) + ".suspicious_contracts " +
					"ENGINE = MergeTree ORDER BY id AS SELECT * FROM " + db.Render("${build}", buildID) + ".suspicious_contracts",
			}
			for _, statement := range statements {
				if err := db.Exec(ctx, statement); err != nil {
					t.Fatalf("copy build: %v", err)
				}
			}
		}
		if err := suspiciouscontracts.Module.RunPublish(ctx, db, build, at); err != nil {
			t.Fatalf("publish %s: %v", build, err)
		}
		return scored.built.Rows(t, history)
	}
	// Later builds are copies of the computed one; only the build identifier
	// and the time recorded in the history differ.
	october := time.Date(2026, 10, 10, 18, 0, 0, 0, time.UTC)

	scored.with(t, nil)
	if rows := publish(buildID, october); len(rows) != 2 {
		t.Fatalf("first publish wrote %d rows, want one per scored contract", len(rows))
	}
	if rows := publish(buildID, october.Add(time.Hour)); len(rows) != 2 {
		t.Fatalf("publishing the same build again wrote rows: %d", len(rows))
	}
	if rows := publish("same_month", october.AddDate(0, 0, 5)); len(rows) != 2 {
		t.Fatalf("an unchanged score in the same month wrote rows: %d", len(rows))
	}
	// 1 November 00:30 in Almaty is still 31 October in UTC: the month is
	// taken in Kazakhstan.
	november := time.Date(2026, 10, 31, 19, 30, 0, 0, time.UTC)
	if rows := publish("next_month", november); len(rows) != 4 {
		t.Fatalf("a new month should add a row per contract, have %d rows", len(rows))
	}

	// A different review band is a change, whatever the month.
	scored.with(t, map[string]float64{"threshold_medium": 0})
	rows := publish("new_band", november.Add(time.Hour))
	if len(rows) != 6 {
		t.Fatalf("a changed level should add a row per contract, have %d rows", len(rows))
	}
	for _, row := range rows {
		if row["build_id"] == "new_band" && row["risk_level"] != "medium" {
			t.Errorf("row of the new band: %v", row)
		}
	}
}
