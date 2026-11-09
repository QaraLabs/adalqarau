// Package companysearch declares the company search: per company, its names,
// signal counts, and risk, nationally and per set of regions.
package companysearch

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Indicators are the count columns, one per indicator the search shows, in
// catalog order. joint_bidders counts pairs and triples together.
var Indicators = []string{
	"contract_sum_increase",
	"partnership_intensity",
	"accelerated_payments",
	"super_dumping",
	"minimal_dumping",
	"joint_bidders",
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
}

func card() []module.Column {
	return []module.Column{
		{Name: "bin", Kind: module.Text},
		// The source identifier of the card that names the company (see
		// the companies table); one per BIN.
		{Name: "pid", Kind: module.Integer},
		{Name: "name_ru", Kind: module.Text},
		{Name: "full_name_ru", Kind: module.Text},
		{Name: "name_kk", Kind: module.Text},
		{Name: "full_name_kk", Kind: module.Text},
		// The position of the company when companies are sorted by
		// name_ru, then BIN and pid, the way PostgreSQL sorts text. Sort by
		// it instead of by the name.
		{Name: "name_order", Kind: module.Integer},
	}
}

func counts() []module.Column {
	columns := make([]module.Column, 0, len(Indicators)+1)
	for _, name := range Indicators {
		columns = append(columns, module.Column{Name: name, Kind: module.Integer})
	}
	// Every signal once.
	return append(columns, module.Column{Name: "total_count", Kind: module.Integer})
}

func columns(groups ...[]module.Column) []module.Column {
	var all []module.Column
	for _, group := range groups {
		all = append(all, group...)
	}
	return all
}

// Module is the projection of the company search.
var Module = module.Module{
	Name:     "company_search",
	Requires: []string{"company_indicator_counts", "company_risk"},
	SQL:      stepSQL,
	Tables: []module.Table{
		{
			// One row per company with a signal, with the national
			// counts. It has no region and is not national: only a caller
			// who may read every region reads it.
			Name: "company_search",
			Key:  []string{"bin", "pid"},
			Columns: columns(card(), counts(), []module.Column{
				// The company's risk over every year, 0 without one.
				{Name: "risk_score", Kind: module.Integer},
				// The company's scored contracts; without any it has no risk.
				{Name: "risk_contracts", Kind: module.Integer},
			}),
		},
		{
			// One row per company and set of regions: the signals reported in
			// exactly those regions. A caller adds up the rows it sees, which
			// counts a signal of several of its regions once. Rows of one
			// region also carry the parts of the company's risk there: the
			// risk over regions is (12 * sum(risk_score_sum) + 8 *
			// max(risk_score_max) * n + 10 * n) div (20 * n), n being
			// sum(risk_contracts).
			Name:    "company_search_regions",
			Regions: "region_ids",
			Key:     []string{"bin", "pid", "region_ids"},
			Columns: columns(card(), []module.Column{{Name: "region_ids", Kind: module.Integers}}, counts(), []module.Column{
				{Name: "risk_score_sum", Kind: module.Integer},
				{Name: "risk_score_max", Kind: module.Integer},
				{Name: "risk_contracts", Kind: module.Integer},
			}),
		},
	},
}
