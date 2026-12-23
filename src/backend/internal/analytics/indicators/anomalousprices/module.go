// Package anomalousprices declares the anomalous prices indicator: planned
// items priced far above the group of comparable items.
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
	Params: []string{"min_price", "percentage_threshold", "min_group_size", "fence_multiplier"},
	SQL:    stepSQL,
	Tables: []module.Table{{
		// An anomaly is identified by its contract and planned item. The row
		// also carries the comparison shown for one anomaly: its group of
		// comparable items, the boundary that decided, and the purchase that
		// stands for the group's median.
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
			// Whether the item is no longer in force: the contract was
			// amended or ended after it was signed for the item.
			{Name: "signed_version", Kind: module.Flag},
			// The prices of the same catalogue code, compared unit, and year:
			// their median, how far above it the compared price is, how many
			// there are, their quartiles, and the lowest price that is an
			// anomaly among them.
			{Name: "goszakup_median_price", Kind: module.Number},
			{Name: "goszakup_deviation_pct", Kind: module.Number},
			{Name: "goszakup_group_size", Kind: module.Integer},
			{Name: "goszakup_lower_quartile", Kind: module.Number},
			{Name: "goszakup_upper_quartile", Kind: module.Number},
			{Name: "goszakup_boundary_price", Kind: module.Number},
			// The portal's reference price, shown beside the group; it has no
			// part in the decision. Missing when there is none. The deviation
			// is negative when the compared price is lower.
			{Name: "enstru_median_price", Kind: module.Number},
			{Name: "enstru_deviation_pct", Kind: module.Number},
			// The purchase priced nearest to the median of the group.
			{Name: "median_contract_id", Kind: module.Integer},
			{Name: "median_contract_plan_id", Kind: module.Integer},
			{Name: "median_customer_bin", Kind: module.Text},
			{Name: "median_supplier_bin", Kind: module.Text},
			{Name: "median_ref_enstru_name", Kind: module.Text},
			{Name: "median_contract_price", Kind: module.Number},
			{Name: "median_signed_version", Kind: module.Flag},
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
