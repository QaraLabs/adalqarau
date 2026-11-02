// Package companyindicatorcounts declares how many signals of each indicator
// name a company: nationally, per year, and per region, and the company's
// signals one by one for callers restricted to some regions.
package companyindicatorcounts

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/indicatorcounts"
)

//go:embed step.sql
var stepSQL string

// Indicators are the count columns, one per indicator, in catalog order.
// joint_bidders is the sum of joint_bidders_pairs and joint_bidders_triples;
// total_count counts every signal once and so leaves those two out.
var Indicators = []string{
	"contract_sum_increase",
	"partnership_intensity",
	"accelerated_payments",
	"super_dumping",
	"minimal_dumping",
	"joint_bidders",
	"joint_bidders_pairs",
	"joint_bidders_triples",
	"anomalous_prices",
	"contract_fragmentation",
	"seasonal_year_end_spike",
	"duplicate_plan_costs",
	"unit_quantity_anomalies",
	"direct_award_concentration",
	"repeated_need",
	"multi_supplier_fragmentation",
	"payment_without_act",
	"shared_supplier_contacts",
	"anomalous_prepayment",
}

func counts() []module.Column {
	columns := make([]module.Column, 0, len(Indicators)+1)
	for _, name := range Indicators {
		columns = append(columns, module.Column{Name: name, Kind: module.Integer})
	}
	return append(columns, module.Column{Name: "total_count", Kind: module.Integer})
}

func columns(groups ...[]module.Column) []module.Column {
	var all []module.Column
	for _, group := range groups {
		all = append(all, group...)
	}
	return all
}

// Module is the projection of signal counts per company.
//
// The national and yearly counts have no region and are not national: in
// PostgreSQL only a caller who may read every region reads them, and any
// other caller counts its own regions. Those callers read
// company_indicator_region_counts, exact for one region, or count a
// company's rows of company_indicator_signals, exact for any set of regions.
var Module = module.Module{
	Name:     "company_indicator_counts",
	Requires: indicatorcounts.Sources,
	SQL:      stepSQL,
	Tables: []module.Table{
		{
			Name:    "company_indicator_counts",
			Key:     []string{"bin"},
			Columns: columns([]module.Column{{Name: "bin", Kind: module.Text}}, counts()),
		},
		{
			// A shared-contacts signal has no year and is counted under year 0.
			Name: "company_indicator_yearly_counts",
			Key:  []string{"bin", "year"},
			Columns: columns([]module.Column{
				{Name: "bin", Kind: module.Text},
				{Name: "year", Kind: module.Integer},
			}, counts()),
		},
		{
			Name:   "company_indicator_region_counts",
			Region: "region_id",
			Key:    []string{"bin", "region_id"},
			Columns: columns([]module.Column{
				{Name: "bin", Kind: module.Text},
				{Name: "region_id", Kind: module.Integer},
			}, counts()),
		},
		{
			// Count distinct (indicator, signal_id) over a company's rows in
			// the caller's regions; a signal has a row per year and region it
			// is reported in.
			Name:   "company_indicator_signals",
			Region: "region_id",
			Key:    []string{"bin", "region_id", "indicator", "signal_id", "year"},
			Columns: []module.Column{
				{Name: "bin", Kind: module.Text},
				// The indicator's key, such as contract_sum_increase; joint
				// bidders are joint_bidders_pairs and joint_bidders_triples.
				{Name: "indicator", Kind: module.Text},
				// The signal's identifier in its indicator's table.
				{Name: "signal_id", Kind: module.Integer},
				{Name: "year", Kind: module.Integer},
				{Name: "region_id", Kind: module.Integer},
			},
		},
	},
}
