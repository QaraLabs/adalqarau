// Package multisupplierfragmentation declares the multi-supplier
// fragmentation indicator: the same item bought through several small direct
// awards within 30 days.
package multisupplierfragmentation

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module is the multi-supplier fragmentation indicator. The 30-day window,
// the contract and supplier counts, and the list of direct-award methods are
// constants of the definition in step.sql.
var Module = module.Module{
	Name:   "multi_supplier_fragmentation",
	Params: []string{"contract_fragmentation_min_sum", "contract_fragmentation_max_sum"},
	SQL:    stepSQL,
	Tables: []module.Table{{
		Name:     "multi_supplier_fragmentation",
		Region:   "region_id",
		Key:      []string{"evidence_key"},
		UniqueID: "id",
		Columns: []module.Column{
			{Name: "id", Kind: module.Integer},
			{Name: "evidence_key", Kind: module.Text},
			{Name: "customer_bin", Kind: module.Text},
			{Name: "customer_name", Kind: module.Text},
			{Name: "ref_enstru_code", Kind: module.Text},
			{Name: "ref_units_code", Kind: module.Text},
			{Name: "ref_enstru_name", Kind: module.Text},
			{Name: "ref_enstru_desc", Kind: module.Text},
			{Name: "ref_enstru_extra_desc", Kind: module.Text},
			{Name: "normalized_description", Kind: module.Text},
			{Name: "fakt_trade_name", Kind: module.Text},
			{Name: "region_id", Kind: module.Integer},
			{Name: "year", Kind: module.Integer},
			{Name: "month_start", Kind: module.Integer},
			{Name: "month_end", Kind: module.Integer},
			{Name: "window_start", Kind: module.Time},
			{Name: "window_end", Kind: module.Time},
			{Name: "total_sum", Kind: module.Number},
			{Name: "avg_month_sum", Kind: module.Number},
			{Name: "months_count", Kind: module.Integer},
			{Name: "contract_count", Kind: module.Integer},
			{Name: "supplier_count", Kind: module.Integer},
			{Name: "contract_ids", Kind: module.Integers},
			{Name: "supplier_bins", Kind: module.Texts},
			{Name: "supplier_names", Kind: module.Texts},
			{Name: "contract_months", Kind: module.Integers},
			{Name: "trd_buy_ids", Kind: module.Integers},
			{Name: "trd_buy_number_annos", Kind: module.Texts},
		},
	}},
}
