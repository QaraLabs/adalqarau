// Package contractfragmentation declares the contract-fragmentation
// indicator: one customer paying one supplier for one TRU code through
// several small direct-award contracts within a block of months.
package contractfragmentation

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module is the contract-fragmentation indicator.
//
// A group's contracts and their payments are tables of their own rather than
// list columns on the group row: each contract carries amounts and a nested
// list of payments, which parallel lists of integers and texts cannot hold.
// The group row keeps only the identifier lists readers filter by.
var Module = module.Module{
	Name:   "contract_fragmentation",
	Params: []string{"min_sum", "max_sum", "month_range"},
	SQL:    stepSQL,
	Tables: []module.Table{
		{
			Name:     "contract_fragmentation",
			Region:   "region_id",
			Key:      []string{"id"},
			UniqueID: "id",
			Columns: []module.Column{
				{Name: "id", Kind: module.Integer},
				{Name: "customer_bin", Kind: module.Text},
				{Name: "customer_name", Kind: module.Text},
				{Name: "customer_full_name", Kind: module.Text},
				{Name: "supplier_bin", Kind: module.Text},
				{Name: "supplier_name", Kind: module.Text},
				{Name: "supplier_full_name", Kind: module.Text},
				{Name: "ref_enstru_code", Kind: module.Text},
				{Name: "ref_enstru_name", Kind: module.Text},
				{Name: "ref_enstru_desc", Kind: module.Text},
				{Name: "ref_enstru_extra_desc", Kind: module.Text},
				{Name: "fakt_trade_name", Kind: module.Text},
				{Name: "region_id", Kind: module.Integer},
				{Name: "year", Kind: module.Integer},
				{Name: "month_start", Kind: module.Integer},
				{Name: "month_end", Kind: module.Integer},
				// Every month of the block, so a month filter is one HasAny.
				{Name: "block_months", Kind: module.Integers},
				{Name: "total_sum", Kind: module.Number},
				{Name: "avg_month_sum", Kind: module.Number},
				{Name: "months_count", Kind: module.Integer},
				{Name: "contract_count", Kind: module.Integer},
				// Missing for a month without payments.
				{Name: "month_sum_01", Kind: module.Number},
				{Name: "month_sum_02", Kind: module.Number},
				{Name: "month_sum_03", Kind: module.Number},
				{Name: "month_sum_04", Kind: module.Number},
				{Name: "month_sum_05", Kind: module.Number},
				{Name: "month_sum_06", Kind: module.Number},
				{Name: "month_sum_07", Kind: module.Number},
				{Name: "month_sum_08", Kind: module.Number},
				{Name: "month_sum_09", Kind: module.Number},
				{Name: "month_sum_10", Kind: module.Number},
				{Name: "month_sum_11", Kind: module.Number},
				{Name: "month_sum_12", Kind: module.Number},
				{Name: "contract_ids", Kind: module.Integers},
				{Name: "trd_buy_ids", Kind: module.Integers},
				{Name: "trd_buy_numbers_anno", Kind: module.Texts},
			},
		},
		{
			Name:   "contract_fragmentation_contracts",
			Region: "region_id",
			Key:    []string{"group_id", "contract_id"},
			Columns: []module.Column{
				{Name: "group_id", Kind: module.Integer},
				{Name: "contract_id", Kind: module.Integer},
				{Name: "region_id", Kind: module.Integer},
				{Name: "contract_number_sys", Kind: module.Text},
				// Days are Asia/Almaty calendar dates, YYYY-MM-DD.
				{Name: "contract_date", Kind: module.Text},
				{Name: "contract_sum", Kind: module.Number},
				{Name: "fakt_sum", Kind: module.Number},
				{Name: "pay_sum", Kind: module.Number},
				{Name: "pay_date", Kind: module.Text},
				{Name: "trd_buy_id", Kind: module.Integer},
				{Name: "trd_buy_number_anno", Kind: module.Text},
			},
		},
		{
			Name:   "contract_fragmentation_payments",
			Region: "region_id",
			Key:    []string{"group_id", "contract_id", "pay_date"},
			Columns: []module.Column{
				{Name: "group_id", Kind: module.Integer},
				{Name: "contract_id", Kind: module.Integer},
				{Name: "region_id", Kind: module.Integer},
				{Name: "pay_date", Kind: module.Text},
				{Name: "pay_sum", Kind: module.Number},
			},
		},
	},
}
