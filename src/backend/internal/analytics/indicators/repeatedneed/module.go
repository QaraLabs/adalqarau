// Package repeatedneed declares the repeated-need indicator: a customer
// contracting the same planned item again within 90 days of an earlier paid
// contract for it.
package repeatedneed

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module is the repeated-need indicator. The 90-day window is a constant of
// the definition in step.sql, so the step takes no parameters.
var Module = module.Module{
	Name: "repeated_need",
	SQL:  stepSQL,
	Tables: []module.Table{{
		Name:   "repeated_need",
		Region: "region_id",
		// A row has the region of its last contract; the earlier ones can be of
		// another.
		Members: &module.Members{List: "contract_ids", Key: "id", Values: map[string]module.MemberValue{
			"contract_ids":         {Expression: "id"},
			"supplier_bins":        {Expression: "supplier_bin"},
			"supplier_names":       {Expression: "supplier_bin", CompanyName: true},
			"contract_months":      {Expression: "toMonth(toTimeZone(crdate, 'Asia/Almaty'))"},
			"trd_buy_ids":          {Expression: "trd_buy_id"},
			"trd_buy_number_annos": {Expression: "trd_buy_number_anno"},
		}},
		Key:      []string{"evidence_key"},
		UniqueID: "id",
		Columns: []module.Column{
			{Name: "id", Kind: module.Integer},
			{Name: "evidence_key", Kind: module.Text},
			{Name: "customer_bin", Kind: module.Text},
			{Name: "customer_name", Kind: module.Text},
			{Name: "ref_enstru_code", Kind: module.Text},
			{Name: "ref_units_code", Kind: module.Text},
			{Name: "normalized_description", Kind: module.Text},
			{Name: "quantity", Kind: module.Number},
			{Name: "allocated_sum", Kind: module.Number},
			{Name: "year", Kind: module.Integer},
			{Name: "region_id", Kind: module.Integer},
			{Name: "anchor_contract_id", Kind: module.Integer},
			{Name: "anchor_contract_date", Kind: module.Time},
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
