// Package indicatorcounts declares the counts of indicator signals per
// financial year and per region that the overview, the regional map, and each
// indicator's list of available years read.
package indicatorcounts

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/yearly"
)

//go:embed step.sql
var stepSQL string

// Sources are the modules whose signals are counted.
var Sources = []string{
	"contract_sum_increase",
	"super_dumping",
	"minimal_dumping",
	"accelerated_payments",
	"anomalous_prices",
	"contract_fragmentation",
	"partnership_intensity",
	"joint_bidders",
	"seasonal_year_end_spike",
	"duplicate_plan_costs",
	"unit_quantity_anomalies",
	"direct_award_concentration",
	"repeated_need",
	"multi_supplier_fragmentation",
	"payment_without_act",
	"shared_supplier_contacts",
}

// Module is the projection of signal counts per indicator.
//
// Both tables are national: every analyst sees the country-wide counts and
// the counts of every region on the overview and the regional map, whatever
// regions they are assigned. A region-restricted caller sums its own regions
// from indicator_counts_by_region with a condition on region_id. That sum
// repeats a signal reported in several of the regions; the API counts
// direct-award and shared-contacts signals from their own tables instead.
var Module = module.Module{
	Name:     "indicator_counts",
	Requires: Sources,
	Params:   []string{yearly.ParamMinYear, yearly.ParamMaxYear},
	SQL:      stepSQL,
	Tables: []module.Table{
		{
			Name:     "indicator_counts_by_year",
			National: true,
			Key:      []string{"indicator", "year"},
			Columns: []module.Column{
				// The catalog identifier, such as CONTRACT_SUM_INCREASE.
				{Name: "indicator", Kind: module.Text},
				{Name: "year", Kind: module.Integer},
				{Name: "signal_count", Kind: module.Integer},
			},
		},
		{
			Name:     "indicator_counts_by_region",
			National: true,
			Key:      []string{"indicator", "year", "region_id"},
			Columns: []module.Column{
				{Name: "indicator", Kind: module.Text},
				{Name: "year", Kind: module.Integer},
				{Name: "region_id", Kind: module.Integer},
				{Name: "signal_count", Kind: module.Integer},
			},
		},
	},
}
