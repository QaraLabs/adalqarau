// Package duplicateplancosts declares the duplicate plan costs indicator:
// planned items repeated inside one contract.
package duplicateplancosts

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module is the duplicate plan costs indicator.
var Module = module.Module{
	Name:   "duplicate_plan_costs",
	Params: []string{"min_duplicate_count"},
	SQL:    stepSQL,
	Tables: []module.Table{
		{
			// A group is identified by its contract and its first item.
			Name:     "duplicate_plan_costs",
			Region:   "region_id",
			Key:      []string{"contract_id", "group_plan_id"},
			UniqueID: "id",
			Columns: []module.Column{
				{Name: "id", Kind: module.Integer},
				{Name: "contract_id", Kind: module.Integer},
				{Name: "group_plan_id", Kind: module.Integer},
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
				{Name: "duplicate_sum", Kind: module.Number},
				{Name: "duplicate_count", Kind: module.Integer},
				{Name: "contract_count", Kind: module.Integer},
				{Name: "duplicate_price", Kind: module.Number},
				{Name: "contract_plan_ids", Kind: module.Integers},
				{Name: "contract_date", Kind: module.Time},
				{Name: "trd_buy_id", Kind: module.Integer},
				{Name: "trd_buy_number_anno", Kind: module.Text},
			},
		},
		{
			// The repeated items behind each row of the main table.
			Name:   "duplicate_plan_costs_items",
			Region: "region_id",
			Key:    []string{"contract_id", "group_plan_id", "contract_plan_id"},
			Columns: []module.Column{
				{Name: "contract_id", Kind: module.Integer},
				{Name: "group_plan_id", Kind: module.Integer},
				{Name: "contract_plan_id", Kind: module.Integer},
				{Name: "region_id", Kind: module.Integer},
				{Name: "ref_enstru_code", Kind: module.Text},
				{Name: "ref_enstru_name", Kind: module.Text},
				{Name: "ref_units_code", Kind: module.Text},
				{Name: "normalized_description", Kind: module.Text},
				{Name: "plan_price", Kind: module.Number},
				{Name: "plan_quantity", Kind: module.Number},
				{Name: "plan_sum", Kind: module.Number},
			},
		},
	},
}
