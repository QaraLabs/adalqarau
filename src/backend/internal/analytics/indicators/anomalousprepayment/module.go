// Package anomalousprepayment declares the anomalous-prepayment indicator:
// planned items whose prepayment share is far above the usual one for the
// same year, procurement method, and subject code.
package anomalousprepayment

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module is the anomalous-prepayment indicator.
var Module = module.Module{
	Name: "anomalous_prepayment",
	Params: []string{
		"min_group_size",
		"minimum_prepayment",
		"early_payment_days",
		"minimum_robust_deviation",
	},
	SQL: stepSQL,
	Tables: []module.Table{{
		Name:     "anomalous_prepayment",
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
			{Name: "prepayment_percentage", Kind: module.Number},
			{Name: "plan_amount", Kind: module.Number},
			{Name: "group_size", Kind: module.Integer},
			{Name: "group_max_prepayment", Kind: module.Number},
			{Name: "group_median_prepayment", Kind: module.Number},
			{Name: "group_mad_prepayment", Kind: module.Number},
			{Name: "robust_deviation", Kind: module.Number},
			{Name: "first_payment_within_window", Kind: module.Flag},
			{Name: "contract_date", Kind: module.Time},
			{Name: "trd_buy_id", Kind: module.Integer},
			{Name: "trd_buy_number_anno", Kind: module.Text},
		},
	}},
}
