// Package directawardconcentration declares the direct-award concentration
// indicator: a customer that awards most of a purchase category directly, and
// most of that to one supplier.
package directawardconcentration

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module is the direct-award concentration indicator. Its thresholds and the
// list of direct-award methods are constants of the definition in step.sql,
// so the step takes no parameters.
var Module = module.Module{
	Name: "direct_award_concentration",
	SQL:  stepSQL,
	Tables: []module.Table{{
		Name:    "direct_award_concentration",
		Regions: "region_ids",
		Members: &module.Members{List: "contract_ids", Key: "id", Values: map[string]module.MemberValue{
			"region_ids":           {Expression: "region_id"},
			"contract_ids":         {Expression: "id"},
			"methods":              {Expression: "fakt_trade_name"},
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
			{Name: "supplier_bin", Kind: module.Text},
			{Name: "supplier_name", Kind: module.Text},
			{Name: "ref_enstru_prefix", Kind: module.Text},
			{Name: "fin_year", Kind: module.Integer},
			{Name: "region_id", Kind: module.Integer},
			{Name: "region_ids", Kind: module.Integers},
			{Name: "direct_amount", Kind: module.Number},
			{Name: "category_direct_amount", Kind: module.Number},
			{Name: "category_total_amount", Kind: module.Number},
			{Name: "supplier_share", Kind: module.Number},
			{Name: "strict_direct_share", Kind: module.Number},
			{Name: "supplier_contract_count", Kind: module.Integer},
			{Name: "direct_contract_count", Kind: module.Integer},
			{Name: "supplier_count", Kind: module.Integer},
			{Name: "contract_ids", Kind: module.Integers},
			{Name: "methods", Kind: module.Texts},
			{Name: "contract_months", Kind: module.Integers},
			{Name: "trd_buy_ids", Kind: module.Integers},
			{Name: "trd_buy_number_annos", Kind: module.Texts},
		},
	}},
}
