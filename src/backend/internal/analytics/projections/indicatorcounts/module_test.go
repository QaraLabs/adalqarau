package indicatorcounts_test

import (
	"context"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/acceleratedpayments"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/anomalousprepayment"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/anomalousprices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/contractfragmentation"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/contractsumincrease"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/directawardconcentration"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/duplicateplancosts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/jointbidders"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/minimaldumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/multisupplierfragmentation"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/partnershipintensity"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/paymentwithoutact"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/repeatedneed"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/seasonalyearendspike"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/sharedsuppliercontacts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/superdumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/unitquantityanomalies"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/indicatorcounts"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// requirements create the tables of every counted indicator. The facts of a
// test are chosen so that none of them reports a signal; the signals are
// inserted by the test instead.
var requirements = []modtest.Step{
	{Module: superdumping.Module, Params: map[string]float64{"sum_threshold": 10_000_000, "percentage_threshold": 20}},
	{Module: minimaldumping.Module, Params: map[string]float64{"sum_threshold": 10_000_000, "percentage_threshold": 5}},
	{Module: acceleratedpayments.Module, Params: map[string]float64{"sum_threshold": 10_000_000, "payment_days": 5}},
	{Module: contractsumincrease.Module, Params: map[string]float64{"sum_threshold": 10_000_000, "percentage_threshold": 15}},
	{Module: partnershipintensity.Module, Params: map[string]float64{"threshold": 0.7, "min_count": 5}},
	{Module: contractfragmentation.Module, Params: map[string]float64{"min_sum": 0, "max_sum": 3_000_000, "month_range": 3}},
	{Module: directawardconcentration.Module},
	{Module: repeatedneed.Module},
	{Module: multisupplierfragmentation.Module, Params: map[string]float64{
		"contract_fragmentation_min_sum": 0, "contract_fragmentation_max_sum": 3_000_000,
	}},
	{Module: paymentwithoutact.Module, Params: map[string]float64{
		"min_cell_contracts": 30, "act_coverage_threshold": 0.8, "minimum_contract_sum": 10_000_000,
		"early_payment_days": 30, "paid_share_threshold": 0.8,
	}},
	{Module: sharedsuppliercontacts.Module},
	{Module: anomalousprepayment.Module, Params: map[string]float64{
		"min_group_size": 30, "minimum_prepayment": 50, "early_payment_days": 15, "minimum_robust_deviation": 4,
	}},
	{Module: seasonalyearendspike.Module, Params: map[string]float64{
		"min_total_sum": 10_000_000, "min_payment_count": 3, "december_share_threshold": 0.4,
		"as_of_exclusive": float64(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Unix()),
	}},
	{Module: duplicateplancosts.Module, Params: map[string]float64{"min_duplicate_count": 2}},
	{Module: unitquantityanomalies.Module, Params: map[string]float64{"min_group_size": 30, "zscore_threshold": 3}},
	{Module: anomalousprices.Module, Params: map[string]float64{"min_price": 100_000, "percentage_threshold": 15}},
	{Module: jointbidders.Module, Params: map[string]float64{
		jointbidders.ParamThreshold: 70, jointbidders.ParamThroughYear: 2025, jointbidders.ParamThroughMonth: 12,
	}},
}

// contract is a contract of a supplier in a year and region. An amendment
// names the root contract it changes.
func contract(id, rootID int64, supplier string, year, region int32) *analyticsv1.ContractSnapshot {
	created := timestamppb.New(time.Date(int(year), 3, 1, 7, 0, 0, 0, time.UTC))
	parentID := int64(0)
	if rootID != id {
		parentID = rootID
	}
	return &analyticsv1.ContractSnapshot{Contract: &analyticsv1.Contract{
		Id: id, RootId: rootID, ParentId: parentID, LastUpdateDate: created, Crdate: created,
		ContractSum: 1000, FinYear: year, RegionId: region, CustomerBin: "900000000001", SupplierBin: supplier,
	}}
}

// signals are rows the indicators would have reported.
var signals = []string{
	// Counted in their year; 2015 is before the first counted year and 2099
	// after the current one.
	`INSERT INTO ${build}.super_dumping (id, year, region_id) VALUES (1, 2025, 7), (2, 2025, 7), (3, 2024, 8), (4, 2015, 7), (5, 2099, 7)`,
	// Region 0 is not a region of the older indicators' map, but it is
	// counted nationally.
	`INSERT INTO ${build}.anomalous_prices (id, year, region_id) VALUES (1, 2025, 0), (2, 2025, 3)`,
	// The newer indicators keep region 0 on the map.
	`INSERT INTO ${build}.payment_without_act (contract_id, year, region_id) VALUES (1, 2025, 0)`,
	// Joint bidders are counted by their pairs.
	`INSERT INTO ${build}.joint_bidders_pairs (id, year, month, region_id) VALUES (1, 2025, 1, 5)`,
	`INSERT INTO ${build}.joint_bidders_triples (id, year, month, region_id) VALUES (1, 2025, 1, 5)`,
	// One signal of contracts in two regions: once nationally, once in each.
	`INSERT INTO ${build}.direct_award_concentration (id, evidence_key, fin_year, region_id, region_ids)
		VALUES (1, 'a', 2025, 0, [2, 4])`,
	`INSERT INTO ${build}.contract_sum_increase (last_id, year, region_id) VALUES (10, 2025, 1)`,
	`INSERT INTO ${build}.partnership_intensity (id, year, region_id) VALUES (1, 2025, 1)`,
	`INSERT INTO ${build}.minimal_dumping (id, year, region_id) VALUES (1, 2025, 1)`,
	`INSERT INTO ${build}.accelerated_payments (id, year, region_id) VALUES (1, 2025, 1)`,
	`INSERT INTO ${build}.contract_fragmentation (id, year, region_id) VALUES (1, 2025, 1)`,
	`INSERT INTO ${build}.seasonal_year_end_spike (id, evidence_key, year, region_id) VALUES (1, 'a', 2025, 1)`,
	`INSERT INTO ${build}.duplicate_plan_costs (id, contract_id, year, region_id) VALUES (1, 1, 2025, 1)`,
	`INSERT INTO ${build}.unit_quantity_anomalies (id, contract_id, year, region_id) VALUES (1, 1, 2025, 1)`,
	`INSERT INTO ${build}.repeated_need (id, evidence_key, year, region_id) VALUES (1, 'a', 2025, 1)`,
	`INSERT INTO ${build}.multi_supplier_fragmentation (id, evidence_key, year, region_id) VALUES (1, 'a', 2025, 1)`,
	`INSERT INTO ${build}.anomalous_prepayment (id, contract_id, year, region_id) VALUES (1, 1, 2025, 1)`,
	// A contacts signal about supplier 1 in a group with supplier 2: counted
	// in the years and regions of supplier 1's root contracts only.
	`INSERT INTO ${build}.shared_supplier_contacts (id, evidence_key, supplier_bin, supplier_bins)
		VALUES (1, 'a', '100000000001', ['100000000001', '100000000002'])`,
}

var fixtures = modtest.Fixtures{Contracts: []*analyticsv1.ContractSnapshot{
	// Two root contracts in one year and region are one signal there.
	contract(101, 101, "100000000001", 2025, 6),
	contract(102, 102, "100000000001", 2025, 6),
	contract(103, 103, "100000000001", 2024, 9),
	// An amendment is not a contract of its own.
	contract(104, 101, "100000000001", 2023, 6),
	// The other member's contract does not count.
	contract(105, 105, "100000000002", 2022, 6),
}}

func build(t *testing.T) *modtest.Built {
	t.Helper()
	built := modtest.Run(t, fixtures, requirements...)
	ctx := context.Background()
	for _, statement := range signals {
		if err := built.DB.Exec(ctx, built.DB.Render(statement, built.BuildID)); err != nil {
			t.Fatalf("insert signal: %v", err)
		}
	}
	if _, err := indicatorcounts.Module.Compute(ctx, built.DB, built.BuildID, map[string]float64{"min_year": 2016, "max_year": 2026}); err != nil {
		t.Fatalf("compute: %v", err)
	}
	return built
}

type key struct {
	indicator    string
	year, region int64
}

func TestCountsSignalsOfEachIndicatorPerYearAndRegion(t *testing.T) {
	built := build(t)

	byYear := map[key]int64{}
	for _, row := range built.Rows(t, indicatorcounts.Module.Tables[0]) {
		byYear[key{text(t, row, "indicator"), integer(t, row, "year"), 0}] = integer(t, row, "signal_count")
	}
	byRegion := map[key]int64{}
	for _, row := range built.Rows(t, indicatorcounts.Module.Tables[1]) {
		byRegion[key{text(t, row, "indicator"), integer(t, row, "year"), integer(t, row, "region_id")}] = integer(t, row, "signal_count")
	}

	wantByYear := map[key]int64{
		{"SUPER_DUMPING", 2025, 0}: 2, {"SUPER_DUMPING", 2024, 0}: 1,
		{"ANOMALOUS_PRICES", 2025, 0}:             2,
		{"PAYMENT_WITHOUT_ACT", 2025, 0}:          1,
		{"JOINT_BIDDERS", 2025, 0}:                1,
		{"DIRECT_AWARD_CONCENTRATION", 2025, 0}:   1,
		{"CONTRACT_SUM_INCREASE", 2025, 0}:        1,
		{"PARTNERSHIP_INTENSITY", 2025, 0}:        1,
		{"MINIMAL_DUMPING", 2025, 0}:              1,
		{"ACCELERATED_PAYMENTS", 2025, 0}:         1,
		{"CONTRACT_FRAGMENTATION", 2025, 0}:       1,
		{"SEASONAL_YEAR_END_SPIKE", 2025, 0}:      1,
		{"DUPLICATE_PLAN_COSTS", 2025, 0}:         1,
		{"UNIT_QUANTITY_ANOMALIES", 2025, 0}:      1,
		{"REPEATED_NEED", 2025, 0}:                1,
		{"MULTI_SUPPLIER_FRAGMENTATION", 2025, 0}: 1,
		{"ANOMALOUS_PREPAYMENT", 2025, 0}:         1,
		{"SHARED_SUPPLIER_CONTACTS", 2025, 0}:     1, {"SHARED_SUPPLIER_CONTACTS", 2024, 0}: 1,
	}
	wantByRegion := map[key]int64{
		{"SUPER_DUMPING", 2025, 7}: 2, {"SUPER_DUMPING", 2024, 8}: 1,
		{"ANOMALOUS_PRICES", 2025, 3}:           1,
		{"PAYMENT_WITHOUT_ACT", 2025, 0}:        1,
		{"JOINT_BIDDERS", 2025, 5}:              1,
		{"DIRECT_AWARD_CONCENTRATION", 2025, 2}: 1, {"DIRECT_AWARD_CONCENTRATION", 2025, 4}: 1,
		{"CONTRACT_SUM_INCREASE", 2025, 1}:        1,
		{"PARTNERSHIP_INTENSITY", 2025, 1}:        1,
		{"MINIMAL_DUMPING", 2025, 1}:              1,
		{"ACCELERATED_PAYMENTS", 2025, 1}:         1,
		{"CONTRACT_FRAGMENTATION", 2025, 1}:       1,
		{"SEASONAL_YEAR_END_SPIKE", 2025, 1}:      1,
		{"DUPLICATE_PLAN_COSTS", 2025, 1}:         1,
		{"UNIT_QUANTITY_ANOMALIES", 2025, 1}:      1,
		{"REPEATED_NEED", 2025, 1}:                1,
		{"MULTI_SUPPLIER_FRAGMENTATION", 2025, 1}: 1,
		{"ANOMALOUS_PREPAYMENT", 2025, 1}:         1,
		{"SHARED_SUPPLIER_CONTACTS", 2025, 6}:     1, {"SHARED_SUPPLIER_CONTACTS", 2024, 9}: 1,
	}
	compare(t, "by year", byYear, wantByYear)
	compare(t, "by region", byRegion, wantByRegion)
}

func compare(t *testing.T, name string, got, want map[key]int64) {
	t.Helper()
	for k, count := range want {
		if got[k] != count {
			t.Errorf("%s %v: got %d signals, want %d", name, k, got[k], count)
		}
	}
	for k, count := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("%s %v: unexpected row with %d signals", name, k, count)
		}
	}
}

// integer and text read a cell of a row and fail the test when it has
// another type.
func integer(t *testing.T, row map[string]any, column string) int64 {
	t.Helper()
	value, ok := row[column].(int64)
	if !ok {
		t.Fatalf("column %s is %T, want an integer", column, row[column])
	}
	return value
}

func text(t *testing.T, row map[string]any, column string) string {
	t.Helper()
	value, ok := row[column].(string)
	if !ok {
		t.Fatalf("column %s is %T, want text", column, row[column])
	}
	return value
}
