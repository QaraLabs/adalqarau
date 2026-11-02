// Package unitquantityanomalies declares the unit quantity anomalies
// indicator: planned items priced far from the items they compare with.
package unitquantityanomalies

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module is the unit quantity anomalies indicator.
var Module = module.Module{
	Name:   "unit_quantity_anomalies",
	Params: []string{"min_group_size", "zscore_threshold"},
	SQL:    stepSQL,
	Tables: []module.Table{
		{
			// An anomaly is identified by its contract and planned item.
			Name:     "unit_quantity_anomalies",
			Region:   "region_id",
			Key:      []string{"contract_id", "contract_plan_id"},
			UniqueID: "id",
			Columns: []module.Column{
				{Name: "id", Kind: module.Integer},
				{Name: "contract_id", Kind: module.Integer},
				{Name: "contract_plan_id", Kind: module.Integer},
				{Name: "customer_bin", Kind: module.Text},
				{Name: "customer_name", Kind: module.Text},
				{Name: "supplier_bin", Kind: module.Text},
				{Name: "supplier_name", Kind: module.Text},
				{Name: "year", Kind: module.Integer},
				{Name: "region_id", Kind: module.Integer},
				{Name: "fakt_trade_name", Kind: module.Text},
				{Name: "ref_enstru_code", Kind: module.Text},
				{Name: "ref_enstru_name", Kind: module.Text},
				{Name: "ref_units_code", Kind: module.Text},
				{Name: "quantity", Kind: module.Number},
				{Name: "amount", Kind: module.Number},
				{Name: "unit_price", Kind: module.Number},
				{Name: "group_avg_unit_price", Kind: module.Number},
				{Name: "group_stddev_unit_price", Kind: module.Number},
				{Name: "zscore", Kind: module.Number},
				{Name: "zscore_abs", Kind: module.Number},
				{Name: "group_size", Kind: module.Integer},
				{Name: "contract_date", Kind: module.Time},
				{Name: "trd_buy_id", Kind: module.Integer},
				{Name: "trd_buy_number_anno", Kind: module.Text},
			},
		},
		{
			// The comparison group of an anomaly: every compared item with the
			// anomaly's catalogue code, unit, and year. A caller restricted to
			// some regions sees the items of those regions only.
			Name:   "unit_quantity_anomalies_items",
			Region: "region_id",
			Key:    []string{"contract_id", "contract_plan_id"},
			Columns: []module.Column{
				{Name: "contract_id", Kind: module.Integer},
				{Name: "contract_plan_id", Kind: module.Integer},
				{Name: "customer_bin", Kind: module.Text},
				{Name: "customer_name", Kind: module.Text},
				{Name: "supplier_bin", Kind: module.Text},
				{Name: "supplier_name", Kind: module.Text},
				{Name: "region_id", Kind: module.Integer},
				{Name: "year", Kind: module.Integer},
				{Name: "ref_enstru_code", Kind: module.Text},
				{Name: "ref_enstru_name", Kind: module.Text},
				{Name: "ref_units_code", Kind: module.Text},
				{Name: "quantity", Kind: module.Number},
				{Name: "amount", Kind: module.Number},
				{Name: "unit_price", Kind: module.Number},
			},
		},
	},
}
