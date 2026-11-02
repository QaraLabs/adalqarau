// Package seasonalyearendspike declares the seasonal year-end spike
// indicator: customer and supplier pairs paid mostly in December.
package seasonalyearendspike

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module is the seasonal year-end spike indicator.
var Module = module.Module{
	Name: "seasonal_year_end_spike",
	// as_of_exclusive is not a business threshold: it is the instant, in Unix
	// seconds, from which payments are too recent to count.
	Params: []string{"min_total_sum", "min_payment_count", "december_share_threshold", "as_of_exclusive"},
	SQL:    stepSQL,
	Tables: []module.Table{
		{
			Name:     "seasonal_year_end_spike",
			Region:   "region_id",
			Key:      []string{"evidence_key"},
			UniqueID: "id",
			Columns: []module.Column{
				{Name: "id", Kind: module.Integer},
				{Name: "evidence_key", Kind: module.Text},
				{Name: "customer_bin", Kind: module.Text},
				{Name: "customer_name", Kind: module.Text},
				{Name: "supplier_bin", Kind: module.Text},
				{Name: "supplier_name", Kind: module.Text},
				{Name: "year", Kind: module.Integer},
				{Name: "region_id", Kind: module.Integer},
				{Name: "fakt_trade_name", Kind: module.Text},
				{Name: "total_sum", Kind: module.Number},
				{Name: "december_sum", Kind: module.Number},
				{Name: "december_share", Kind: module.Number},
				{Name: "average_month_sum", Kind: module.Number},
				{Name: "payment_count", Kind: module.Integer},
				{Name: "december_payment_count", Kind: module.Integer},
				{Name: "contract_count", Kind: module.Integer},
				{Name: "contract_ids", Kind: module.Integers},
				{Name: "trd_buy_ids", Kind: module.Integers},
				{Name: "trd_buy_number_annos", Kind: module.Texts},
			},
		},
		{
			// The payments behind each row of the main table.
			Name:   "seasonal_year_end_spike_payments",
			Region: "region_id",
			Key:    []string{"evidence_key", "contract_id", "ordinal"},
			Columns: []module.Column{
				{Name: "evidence_key", Kind: module.Text},
				{Name: "region_id", Kind: module.Integer},
				{Name: "year", Kind: module.Integer},
				{Name: "contract_id", Kind: module.Integer},
				{Name: "contract_number_sys", Kind: module.Text},
				{Name: "trd_buy_id", Kind: module.Integer},
				{Name: "trd_buy_number_anno", Kind: module.Text},
				{Name: "contract_payment_sum", Kind: module.Number},
				{Name: "ordinal", Kind: module.Integer},
				{Name: "pay_date", Kind: module.Time},
				{Name: "pay_sum", Kind: module.Number},
				{Name: "in_december", Kind: module.Flag},
			},
		},
	},
}
