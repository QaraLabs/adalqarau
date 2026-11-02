// Package contractsumincrease declares the contract-sum-increase indicator:
// amendment chains that raised the sum of the original contract.
package contractsumincrease

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module is the contract-sum-increase indicator.
var Module = module.Module{
	Name:   "contract_sum_increase",
	Params: []string{"sum_threshold", "percentage_threshold"},
	SQL:    stepSQL,
	Tables: []module.Table{
		{
			Name:   "contract_sum_increase",
			Region: "region_id",
			Key:    []string{"last_id"},
			Columns: []module.Column{
				{Name: "last_id", Kind: module.Integer},
				{Name: "first_id", Kind: module.Integer},
				{Name: "contract_sum_diff_percent", Kind: module.Number},
				{Name: "fakt_sum_diff_percent", Kind: module.Number},
				{Name: "first_contract_sum", Kind: module.Number},
				{Name: "last_contract_sum", Kind: module.Number},
				{Name: "contract_count", Kind: module.Integer},
				{Name: "fakt_trade_name", Kind: module.Text},
				{Name: "customer_bin", Kind: module.Text},
				{Name: "customer_name", Kind: module.Text},
				{Name: "supplier_bin", Kind: module.Text},
				{Name: "supplier_name", Kind: module.Text},
				{Name: "region_id", Kind: module.Integer},
				{Name: "year", Kind: module.Integer},
				{Name: "last_contract_date", Kind: module.Time},
				{Name: "trd_buy_id", Kind: module.Integer},
				{Name: "trd_buy_number_anno", Kind: module.Text},
			},
		},
		{
			Name:   "contract_sum_increase_contracts",
			Region: "region_id",
			Key:    []string{"root_id", "contract_id"},
			Columns: []module.Column{
				{Name: "root_id", Kind: module.Integer},
				{Name: "contract_id", Kind: module.Integer},
				{Name: "contract_sum", Kind: module.Number},
				{Name: "fakt_sum", Kind: module.Number},
				{Name: "parent_id", Kind: module.Integer},
				{Name: "customer_bin", Kind: module.Text},
				{Name: "supplier_bin", Kind: module.Text},
				{Name: "crdate", Kind: module.Time},
				{Name: "last_update_date", Kind: module.Time},
				{Name: "fin_year", Kind: module.Integer},
				{Name: "region_id", Kind: module.Integer},
			},
		},
	},
}
