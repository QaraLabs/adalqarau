// Package superdumping declares the super-dumping indicator: root contracts
// signed far below their planned amount.
package superdumping

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module is the super-dumping indicator.
var Module = module.Module{
	Name:   "super_dumping",
	Params: []string{"sum_threshold", "percentage_threshold"},
	SQL:    stepSQL,
	Tables: []module.Table{{
		Name:   "super_dumping",
		Region: "region_id",
		Key:    []string{"id"},
		Columns: []module.Column{
			{Name: "id", Kind: module.Integer},
			{Name: "dumping_percentage", Kind: module.Number},
			{Name: "total_planned_sum", Kind: module.Number},
			{Name: "total_contract_sum", Kind: module.Number},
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
