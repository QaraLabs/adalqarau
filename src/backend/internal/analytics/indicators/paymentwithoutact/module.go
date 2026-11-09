// Package paymentwithoutact declares the payment-without-act indicator: root
// contracts paid although no act exists anywhere in their chain.
package paymentwithoutact

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module is the payment-without-act indicator.
var Module = module.Module{
	Name: "payment_without_act",
	Params: []string{
		"min_cell_contracts",
		"act_coverage_threshold",
		"minimum_contract_sum",
		"early_payment_days",
		"paid_share_threshold",
	},
	SQL: stepSQL,
	Tables: []module.Table{{
		Name:   "payment_without_act",
		Region: "region_id",
		Key:    []string{"contract_id"},
		Columns: []module.Column{
			{Name: "contract_id", Kind: module.Integer},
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
			{Name: "enstru_code_count", Kind: module.Integer},
			{Name: "contract_sum", Kind: module.Number},
			{Name: "paid_sum", Kind: module.Number},
			{Name: "paid_share", Kind: module.Number},
			{Name: "first_payment_date", Kind: module.Time},
			{Name: "first_payment_days", Kind: module.Number},
			{Name: "act_coverage", Kind: module.Number},
			{Name: "coverage_contract_count", Kind: module.Integer},
			{Name: "coverage_act_contract_count", Kind: module.Integer},
			{Name: "contract_date", Kind: module.Time},
			{Name: "trd_buy_id", Kind: module.Integer},
			{Name: "trd_buy_number_anno", Kind: module.Text},
		},
	}},
}
