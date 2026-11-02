// Package anomalousprices declares the anomalous prices indicator: planned
// items priced far from the market median of comparable items or from the
// portal's reference price.
package anomalousprices

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module is the anomalous prices indicator. Besides contracts and planned
// items it reads the reference prices frozen by the snapshot step.
var Module = module.Module{
	Name:   "anomalous_prices",
	Params: []string{"min_price", "percentage_threshold"},
	SQL:    stepSQL,
	Tables: []module.Table{{
		// An anomaly is identified by its contract and planned item. The row
		// also carries the comparison shown for one anomaly: the basis that
		// made it an anomaly and the purchase that stands for the market
		// median.
		Name:     "anomalous_prices",
		Region:   "region_id",
		Key:      []string{"contract_id", "contract_plan_id"},
		UniqueID: "id",
		Columns: []module.Column{
			{Name: "id", Kind: module.Integer},
			{Name: "contract_id", Kind: module.Integer},
			{Name: "contract_plan_id", Kind: module.Integer},
			{Name: "ref_enstru_code", Kind: module.Text},
			{Name: "ref_enstru_name", Kind: module.Text},
			{Name: "ref_units_code", Kind: module.Text},
			{Name: "actual_price", Kind: module.Number},
			// The number of pieces read from the description; 0 when the
			// actual price is compared.
			{Name: "extracted_quantity", Kind: module.Integer},
			{Name: "compared_price", Kind: module.Number},
			{Name: "compared_unit_code", Kind: module.Text},
			{Name: "compared_to", Kind: module.Text},
			// "goszakup" for the market median, "enstru" for the reference
			// price. The three columns after it describe that comparison.
			{Name: "compared_to_source", Kind: module.Text},
			{Name: "median_price", Kind: module.Number},
			{Name: "deviation_pct", Kind: module.Number},
			{Name: "above_median", Kind: module.Flag},
			// Missing when there is no market median to compare with.
			{Name: "goszakup_median_price", Kind: module.Number},
			{Name: "goszakup_deviation_pct", Kind: module.Number},
			{Name: "goszakup_group_size", Kind: module.Integer},
			// Missing when there is no reference price to compare with.
			{Name: "enstru_median_price", Kind: module.Number},
			{Name: "enstru_deviation_pct", Kind: module.Number},
			// The purchase priced nearest to the market median, in the
			// anomaly's year, catalogue code, and compared unit. Empty when
			// the reference price is the basis.
			{Name: "median_contract_id", Kind: module.Integer},
			{Name: "median_contract_plan_id", Kind: module.Integer},
			{Name: "median_customer_bin", Kind: module.Text},
			{Name: "median_supplier_bin", Kind: module.Text},
			{Name: "median_ref_enstru_name", Kind: module.Text},
			{Name: "median_contract_price", Kind: module.Number},
			{Name: "customer_bin", Kind: module.Text},
			{Name: "customer_name", Kind: module.Text},
			{Name: "supplier_bin", Kind: module.Text},
			{Name: "supplier_name", Kind: module.Text},
			{Name: "region_id", Kind: module.Integer},
			{Name: "year", Kind: module.Integer},
			{Name: "fakt_trade_name", Kind: module.Text},
			{Name: "contract_date", Kind: module.Time},
			{Name: "trd_buy_id", Kind: module.Integer},
			{Name: "trd_buy_number_anno", Kind: module.Text},
		},
	}},
}
