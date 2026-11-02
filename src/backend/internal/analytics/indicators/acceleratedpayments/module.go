// Package acceleratedpayments declares the accelerated-payments indicator:
// contracts paid within days of being signed.
package acceleratedpayments

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module is the accelerated-payments indicator.
var Module = module.Module{
	Name:   "accelerated_payments",
	Params: []string{"sum_threshold", "payment_days"},
	SQL:    stepSQL,
	Tables: []module.Table{{
		Name:   "accelerated_payments",
		Region: "region_id",
		Key:    []string{"id"},
		Columns: []module.Column{
			{Name: "id", Kind: module.Integer},
			{Name: "contract_number_sys", Kind: module.Text},
			{Name: "reference_date", Kind: module.Time},
			{Name: "pay_date", Kind: module.Time},
			{Name: "pay_sum", Kind: module.Number},
			{Name: "act_types", Kind: module.Integers},
			{Name: "fakt_trade_name", Kind: module.Text},
			{Name: "customer_bin", Kind: module.Text},
			{Name: "customer_name", Kind: module.Text},
			{Name: "supplier_bin", Kind: module.Text},
			{Name: "supplier_name", Kind: module.Text},
			{Name: "region_id", Kind: module.Integer},
			{Name: "year", Kind: module.Integer},
			{Name: "contract_date", Kind: module.Time},
			{Name: "trd_buy_id", Kind: module.Integer},
			{Name: "trd_buy_number_anno", Kind: module.Text},
		},
	}},
}
