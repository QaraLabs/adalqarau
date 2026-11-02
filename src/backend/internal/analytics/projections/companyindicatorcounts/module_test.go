package companyindicatorcounts_test

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"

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
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/companyindicatorcounts"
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

// BINs of the companies of the tests.
const (
	customer = "900000000001"
	supplier = "100000000001"
	other    = "100000000002"
	third    = "100000000003"
)

// signals are rows the indicators would have reported.
var signals = []string{
	// A customer and a supplier take part; an empty BIN is not a company.
	`INSERT INTO ${build}.super_dumping (id, customer_bin, supplier_bin, year, region_id) VALUES
		(1, '900000000001', '100000000001', 2025, 7), (2, '900000000001', '', 2024, 7)`,
	// A company on both sides of a signal is counted once.
	`INSERT INTO ${build}.minimal_dumping (id, customer_bin, supplier_bin, year, region_id) VALUES
		(1, '100000000003', '100000000003', 2025, 7)`,
	// The customer and the suppliers of the contracts of a repeated need.
	`INSERT INTO ${build}.repeated_need (id, evidence_key, customer_bin, supplier_bins, year, region_id) VALUES
		(1, 'a', '900000000001', ['100000000001', '100000000002', ''], 2025, 7)`,
	`INSERT INTO ${build}.multi_supplier_fragmentation (id, evidence_key, customer_bin, supplier_bins, year, region_id) VALUES
		(1, 'a', '900000000001', ['100000000002'], 2025, 7)`,
	// Every participant of a pair and of a triple; each is one joint-bidders
	// signal.
	`INSERT INTO ${build}.joint_bidders_pairs (id, participant_bin_1, participant_bin_2, year, month, region_id) VALUES
		(1, '100000000001', '100000000002', 2025, 1, 7)`,
	`INSERT INTO ${build}.joint_bidders_triples (id, participant_bin_1, participant_bin_2, participant_bin_3, year, month, region_id) VALUES
		(1, '100000000001', '100000000002', '100000000003', 2025, 1, 8)`,
	// One signal of contracts in two regions: once nationally, once in each
	// region.
	`INSERT INTO ${build}.direct_award_concentration (id, evidence_key, customer_bin, supplier_bin, fin_year, region_id, region_ids)
		VALUES (1, 'a', '900000000001', '100000000001', 2025, 0, [7, 8])`,
	// Only the supplier the contacts signal is about takes part; it is
	// reported in two years of one region and one year of another.
	`INSERT INTO ${build}.shared_supplier_contacts (id, evidence_key, supplier_bin, supplier_bins) VALUES
		(1, 'a', '100000000001', ['100000000001', '100000000002'])`,
	`INSERT INTO ${build}.shared_supplier_contact_dimensions (id, evidence_key, year, region_id, supplier_bin) VALUES
		(1, 'a', 2024, 7, '100000000001'), (1, 'a', 2025, 7, '100000000001'), (1, 'a', 2025, 8, '100000000001')`,
	`INSERT INTO ${build}.contract_sum_increase (last_id, customer_bin, supplier_bin, year, region_id) VALUES
		(10, '900000000001', '100000000001', 2025, 7)`,
	`INSERT INTO ${build}.partnership_intensity (id, customer_bin, supplier_bin, year, region_id) VALUES
		(1, '900000000001', '100000000001', 2025, 7)`,
	`INSERT INTO ${build}.accelerated_payments (id, customer_bin, supplier_bin, year, region_id) VALUES
		(1, '900000000001', '100000000001', 2025, 7)`,
	`INSERT INTO ${build}.anomalous_prices (id, customer_bin, supplier_bin, year, region_id) VALUES
		(1, '900000000001', '100000000001', 2025, 7)`,
	`INSERT INTO ${build}.contract_fragmentation (id, customer_bin, supplier_bin, year, region_id) VALUES
		(1, '900000000001', '100000000001', 2025, 7)`,
	`INSERT INTO ${build}.seasonal_year_end_spike (id, evidence_key, customer_bin, supplier_bin, year, region_id) VALUES
		(1, 'a', '900000000001', '100000000001', 2025, 7)`,
	`INSERT INTO ${build}.duplicate_plan_costs (id, contract_id, customer_bin, supplier_bin, year, region_id) VALUES
		(1, 1, '900000000001', '100000000001', 2025, 7)`,
	`INSERT INTO ${build}.unit_quantity_anomalies (id, contract_id, customer_bin, supplier_bin, year, region_id) VALUES
		(1, 1, '900000000001', '100000000001', 2025, 7)`,
	`INSERT INTO ${build}.payment_without_act (contract_id, customer_bin, supplier_bin, year, region_id) VALUES
		(1, '900000000001', '100000000001', 2025, 7)`,
	`INSERT INTO ${build}.anomalous_prepayment (id, contract_id, customer_bin, supplier_bin, year, region_id) VALUES
		(1, 1, '900000000001', '100000000001', 2025, 7)`,
}

func build(t *testing.T) *modtest.Built {
	t.Helper()
	built := modtest.Run(t, modtest.Fixtures{}, requirements...)
	ctx := context.Background()
	for _, statement := range signals {
		if err := built.DB.Exec(ctx, built.DB.Render(statement, built.BuildID)); err != nil {
			t.Fatalf("insert signal: %v", err)
		}
	}
	if _, err := companyindicatorcounts.Module.Compute(ctx, built.DB, built.BuildID, nil); err != nil {
		t.Fatalf("compute: %v", err)
	}
	return built
}

// counts is a row's nonzero counts by column.
type counts map[string]int64

func countsOf(t *testing.T, row map[string]any) counts {
	t.Helper()
	result := counts{}
	for _, name := range append(slices.Clone(companyindicatorcounts.Indicators), "total_count") {
		if value := integer(t, row, name); value != 0 {
			result[name] = value
		}
	}
	return result
}

// every is one signal of each indicator the supplier takes part in as a
// customer's counterparty.
var every = counts{
	"contract_sum_increase": 1, "partnership_intensity": 1, "accelerated_payments": 1, "super_dumping": 1,
	"anomalous_prices": 1, "contract_fragmentation": 1, "seasonal_year_end_spike": 1,
	"duplicate_plan_costs": 1, "unit_quantity_anomalies": 1, "direct_award_concentration": 1,
	"repeated_need": 1, "payment_without_act": 1, "anomalous_prepayment": 1,
}

func with(base counts, changes counts) counts {
	result := maps.Clone(base)
	maps.Copy(result, changes)
	var total int64
	for name, value := range result {
		if name != "joint_bidders_pairs" && name != "joint_bidders_triples" && name != "total_count" {
			total += value
		}
	}
	result["total_count"] = total
	return result
}

func TestCountsEachSignalOnceForEveryCompanyTakingPart(t *testing.T) {
	built := build(t)
	tables := companyindicatorcounts.Module.Tables
	jointBoth := counts{"joint_bidders": 2, "joint_bidders_pairs": 1, "joint_bidders_triples": 1}
	triple := counts{"joint_bidders": 1, "joint_bidders_triples": 1}
	pair := counts{"joint_bidders": 1, "joint_bidders_pairs": 1}

	t.Run("nationally", func(t *testing.T) {
		got := map[string]counts{}
		for _, row := range built.Rows(t, tables[0]) {
			got[text(t, row, "bin")] = countsOf(t, row)
		}
		compareCounts(t, got, map[string]counts{
			customer: with(every, counts{"super_dumping": 2, "multi_supplier_fragmentation": 1}),
			supplier: with(with(every, jointBoth), counts{"shared_supplier_contacts": 1}),
			other:    with(jointBoth, counts{"repeated_need": 1, "multi_supplier_fragmentation": 1}),
			third:    with(triple, counts{"minimal_dumping": 1}),
		})
	})

	t.Run("per year, with contacts under year 0", func(t *testing.T) {
		type binYear struct {
			bin  string
			year int64
		}
		got := map[binYear]counts{}
		for _, row := range built.Rows(t, tables[1]) {
			got[binYear{text(t, row, "bin"), integer(t, row, "year")}] = countsOf(t, row)
		}
		compareCounts(t, got, map[binYear]counts{
			{customer, 2025}: with(every, counts{"multi_supplier_fragmentation": 1}),
			{customer, 2024}: with(counts{"super_dumping": 1}, nil),
			{supplier, 2025}: with(every, jointBoth),
			{supplier, 0}:    with(counts{"shared_supplier_contacts": 1}, nil),
			{other, 2025}:    with(jointBoth, counts{"repeated_need": 1, "multi_supplier_fragmentation": 1}),
			{third, 2025}:    with(triple, counts{"minimal_dumping": 1}),
		})
	})

	t.Run("per region, once however many years", func(t *testing.T) {
		type binRegion struct {
			bin    string
			region int64
		}
		got := map[binRegion]counts{}
		for _, row := range built.Rows(t, tables[2]) {
			got[binRegion{text(t, row, "bin"), integer(t, row, "region_id")}] = countsOf(t, row)
		}
		dac := counts{"direct_award_concentration": 1}
		compareCounts(t, got, map[binRegion]counts{
			{customer, 7}: with(every, counts{"super_dumping": 2, "multi_supplier_fragmentation": 1}),
			{customer, 8}: with(dac, nil),
			{supplier, 7}: with(with(every, pair), counts{"shared_supplier_contacts": 1}),
			{supplier, 8}: with(with(dac, triple), counts{"shared_supplier_contacts": 1}),
			{other, 7}:    with(pair, counts{"repeated_need": 1, "multi_supplier_fragmentation": 1}),
			{other, 8}:    with(triple, nil),
			{third, 7}:    with(counts{"minimal_dumping": 1}, nil),
			{third, 8}:    with(triple, nil),
		})
	})

	t.Run("one row per year and region a signal is reported in", func(t *testing.T) {
		var got []string
		for _, row := range built.Rows(t, tables[3]) {
			if indicator := row["indicator"]; indicator == "shared_supplier_contacts" || indicator == "direct_award_concentration" {
				got = append(got, fmt.Sprintf("%s %s %d %d %d", row["bin"], indicator, row["signal_id"], row["year"], row["region_id"]))
			}
		}
		want := []string{
			"100000000001 direct_award_concentration 1 2025 7",
			"100000000001 direct_award_concentration 1 2025 8",
			"100000000001 shared_supplier_contacts 1 2024 7",
			"100000000001 shared_supplier_contacts 1 2025 7",
			"100000000001 shared_supplier_contacts 1 2025 8",
			"900000000001 direct_award_concentration 1 2025 7",
			"900000000001 direct_award_concentration 1 2025 8",
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("rows:\n got %q\nwant %q", got, want)
		}
	})
}

func compareCounts[K comparable](t *testing.T, got, want map[K]counts) {
	t.Helper()
	for k, values := range want {
		if !maps.Equal(got[k], values) {
			t.Errorf("%v:\n got %v\nwant %v", k, got[k], values)
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("%v: unexpected row %v", k, got[k])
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
