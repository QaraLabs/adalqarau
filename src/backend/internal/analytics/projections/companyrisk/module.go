// Package companyrisk declares the review-priority score summarised per
// company: its risk and how many of its contracts are in each review band,
// and the monthly trend of its risk, nationally and per region.
//
// Memory does not grow with the number of companies or with the history.
// Every aggregation reads a table sorted by its group key, the history is
// read only for the months of the trend, and the one join, of the trend's
// scores with their contracts, runs in batches of a fixed number of contracts.
package companyrisk

import "github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"

// ParamAsOf is the instant, in Unix seconds, that the build's scores stand
// for in the trend. It is not a business threshold: the API passes the
// scheduled time of the build, so every attempt of one build computes the
// same trend. The trend tables cover its calendar month in Kazakhstan and the
// five months before it, the window the company page shows.
const ParamAsOf = "as_of"

func keyed(columns ...module.Column) []module.Column {
	return append([]module.Column{
		{Name: "bin", Kind: module.Text},
		// The financial year, or 0 for all of them together.
		{Name: "year", Kind: module.Integer},
	}, columns...)
}

// Module is the projection of the review-priority score per company.
//
// company_risk and company_risk_trend have no region and are not national:
// only a caller who may read every region reads them, as in PostgreSQL. Any
// other caller reads the regional tables, one row per region, and combines
// the regions it may see: the risk of several rows is
// round(sum(score_sum) / sum(contracts_count) * 0.6 + max(score_max) * 0.4),
// halves up; counts add up. A row's risk_score is exact for its own region.
var Module = module.Module{
	Name:     "company_risk",
	Requires: []string{"suspicious_contracts"},
	Params:   []string{ParamAsOf},
	Run:      run,
	Tables: []module.Table{
		{
			Name: "company_risk",
			Key:  []string{"bin", "year"},
			Columns: keyed(
				module.Column{Name: "risk_score", Kind: module.Integer},
				module.Column{Name: "suspicious_contracts_count", Kind: module.Integer},
				module.Column{Name: "high_risk_contracts_count", Kind: module.Integer},
				module.Column{Name: "medium_risk_contracts_count", Kind: module.Integer},
				module.Column{Name: "low_risk_contracts_count", Kind: module.Integer},
			),
		},
		{
			Name: "company_risk_trend",
			Key:  []string{"bin", "year", "period"},
			Columns: keyed(
				// The first instant of the calendar month in Kazakhstan.
				module.Column{Name: "period", Kind: module.Time},
				module.Column{Name: "risk_score", Kind: module.Integer},
				module.Column{Name: "contracts_count", Kind: module.Integer},
			),
		},
		{
			Name:   "company_regional_risk",
			Region: "region_id",
			Key:    []string{"bin", "year", "region_id"},
			Columns: keyed(
				module.Column{Name: "region_id", Kind: module.Integer},
				module.Column{Name: "risk_score", Kind: module.Integer},
				module.Column{Name: "score_sum", Kind: module.Integer},
				module.Column{Name: "score_max", Kind: module.Integer},
				module.Column{Name: "contracts_count", Kind: module.Integer},
				module.Column{Name: "high_count", Kind: module.Integer},
				module.Column{Name: "medium_count", Kind: module.Integer},
				module.Column{Name: "low_count", Kind: module.Integer},
			),
		},
		{
			Name:   "company_regional_risk_trend",
			Region: "region_id",
			Key:    []string{"bin", "year", "region_id", "period"},
			Columns: keyed(
				module.Column{Name: "region_id", Kind: module.Integer},
				module.Column{Name: "period", Kind: module.Time},
				module.Column{Name: "risk_score", Kind: module.Integer},
				module.Column{Name: "score_sum", Kind: module.Integer},
				module.Column{Name: "score_max", Kind: module.Integer},
				module.Column{Name: "contracts_count", Kind: module.Integer},
			),
		},
	},
}
