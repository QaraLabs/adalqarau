// Package facts declares the facts readers ask for directly: a contract and
// what happened under it, the tenders and company cards behind a page, and the
// registers. The snapshot step freezes these tables, so like every other read
// they are as of the published build. The module adds the two small tables
// that make its reads cheap.
package facts

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// Module declares the facts.
var Module = module.Module{
	Name: "facts",
	SQL:  stepSQL,
	Tables: []module.Table{
		{
			// Catalogue codes only say what is being bought.
			Name: "enstru_codes", National: true, Key: []string{"ref_enstru_code"},
			Columns: []module.Column{
				{Name: "ref_enstru_code", Kind: module.Text},
				{Name: "ref_units_code", Kind: module.Text},
			},
		},
		{
			Name: "plan_prices", Region: "region_id",
			Key: []string{"ref_enstru_code", "ref_units_code", "created_on", "region_id"},
			Columns: []module.Column{
				{Name: "ref_enstru_code", Kind: module.Text},
				{Name: "ref_units_code", Kind: module.Text},
				{Name: "created_on", Kind: module.Time},
				{Name: "region_id", Kind: module.Integer},
				{Name: "price_sum", Kind: module.Number},
				{Name: "price_count", Kind: module.Integer},
			},
		},
		{
			Name: "contracts", Region: "region_id", Key: []string{"id"},
			Columns: []module.Column{
				{Name: "id", Kind: module.Integer},
				{Name: "last_update_date", Kind: module.Time},
				{Name: "root_id", Kind: module.Integer},
				{Name: "parent_id", Kind: module.Integer},
				{Name: "trd_buy_id", Kind: module.Integer},
				{Name: "contract_number_sys", Kind: module.Text},
				{Name: "fin_year", Kind: module.Integer},
				{Name: "region_id", Kind: module.Integer},
				{Name: "customer_bin", Kind: module.Text},
				{Name: "supplier_bin", Kind: module.Text},
				{Name: "customer_legal_address", Kind: module.Text},
				{Name: "supplier_legal_address", Kind: module.Text},
				{Name: "contract_sum", Kind: module.Number},
				{Name: "fakt_sum", Kind: module.Number},
				{Name: "deleted", Kind: module.Flag},
				{Name: "ref_contract_status_id", Kind: module.Integer},
				{Name: "ref_contract_type_id", Kind: module.Integer},
				{Name: "ref_contract_cancel_id", Kind: module.Integer},
				{Name: "fakt_trade_name", Kind: module.Text},
				{Name: "fakt_trade_name_kk", Kind: module.Text},
				{Name: "ref_contract_status_name", Kind: module.Text},
				{Name: "ref_contract_status_name_kk", Kind: module.Text},
				{Name: "ref_contract_cancel_name", Kind: module.Text},
				{Name: "ref_contract_cancel_name_kk", Kind: module.Text},
				{Name: "crdate", Kind: module.Time},
				{Name: "sign_date", Kind: module.Time},
				{Name: "ec_end_date", Kind: module.Time},
				{Name: "plan_exec_date", Kind: module.Time},
				{Name: "fakt_exec_date", Kind: module.Time},
				{Name: "contract_end_date", Kind: module.Time},
				{Name: "ref_currency_code", Kind: module.Text},
				{Name: "exchange_rate", Kind: module.Number},
			},
		},
		// Acts, payments, and participants have no region. A reader first finds
		// what the caller may see in contracts, then asks for its rows with an
		// all-regions scope.
		{
			Name: "contract_acts", Key: []string{"contract_id", "ordinal"},
			Columns: []module.Column{
				{Name: "contract_id", Kind: module.Integer},
				{Name: "ordinal", Kind: module.Integer},
				{Name: "id", Kind: module.Integer},
				{Name: "number_act", Kind: module.Text},
				{Name: "status_id", Kind: module.Integer},
				{Name: "status_name_ru", Kind: module.Text},
				{Name: "status_name_kk", Kind: module.Text},
				{Name: "is_deleted", Kind: module.Flag},
				{Name: "day_overdue", Kind: module.Integer},
				{Name: "sum_fine", Kind: module.Number},
				{Name: "akt_date", Kind: module.Time},
				{Name: "approve_date", Kind: module.Time},
				{Name: "revoke_date", Kind: module.Time},
				{Name: "create_date_act", Kind: module.Time},
			},
		},
		{
			Name: "contract_payments", Key: []string{"contract_id", "ordinal"},
			Columns: []module.Column{
				{Name: "contract_id", Kind: module.Integer},
				{Name: "ordinal", Kind: module.Integer},
				{Name: "id", Kind: module.Integer},
				{Name: "pay_sum", Kind: module.Number},
				{Name: "currency", Kind: module.Text},
				{Name: "rate", Kind: module.Number},
				{Name: "pay_date", Kind: module.Time},
			},
		},
		{
			Name: "tender_participants", Key: []string{"trd_buy_id", "ordinal"},
			Columns: []module.Column{
				{Name: "trd_buy_id", Kind: module.Integer},
				{Name: "ordinal", Kind: module.Integer},
				{Name: "supplier_bin", Kind: module.Text},
			},
		},
		{
			// Names and contacts of a company are shown wherever it appears,
			// whatever the caller's regions.
			Name: "companies", National: true, Key: []string{"bin"},
			Columns: []module.Column{
				{Name: "bin", Kind: module.Text},
				{Name: "pid", Kind: module.Integer},
				{Name: "name_ru", Kind: module.Text},
				{Name: "full_name_ru", Kind: module.Text},
				{Name: "name_kk", Kind: module.Text},
				{Name: "full_name_kk", Kind: module.Text},
				{Name: "email", Kind: module.Text},
				{Name: "phone", Kind: module.Text},
				{Name: "website", Kind: module.Text},
				{Name: "country_code", Kind: module.Text},
				{Name: "qvazi", Kind: module.Flag},
				{Name: "customer", Kind: module.Flag},
				{Name: "organizer", Kind: module.Flag},
				{Name: "mark_national_company", Kind: module.Flag},
				{Name: "supplier", Kind: module.Flag},
				{Name: "year", Kind: module.Integer},
				{Name: "type_supplier", Kind: module.Integer},
			},
		},
		{
			Name: "reference_prices", National: true,
			Key: []string{"ref_enstru_code", "ref_units_code", "year"},
			Columns: []module.Column{
				{Name: "ref_enstru_code", Kind: module.Text},
				{Name: "ref_units_code", Kind: module.Text},
				{Name: "year", Kind: module.Integer},
			},
		},
		{
			Name: "rnu_entries", Regions: "regions", Key: []string{"supplier_bin", "source_entry_id"},
			Columns: []module.Column{
				{Name: "supplier_bin", Kind: module.Text},
				{Name: "source_entry_id", Kind: module.Text},
				{Name: "rnu_id", Kind: module.Integer},
				{Name: "supplier_name_ru", Kind: module.Text},
				{Name: "supplier_name_kk", Kind: module.Text},
				{Name: "reason_id", Kind: module.Integer},
				{Name: "source_system_id", Kind: module.Integer},
				{Name: "start_date", Kind: module.Time},
				{Name: "end_date", Kind: module.Time},
				{Name: "index_date", Kind: module.Time},
				{Name: "regions", Kind: module.Integers},
			},
		},
		{
			Name: "active_tenders", Region: "customer_region_id", Key: []string{"id"},
			Columns: []module.Column{
				{Name: "id", Kind: module.Integer},
				{Name: "number", Kind: module.Text},
				{Name: "name_ru", Kind: module.Text},
				{Name: "name_kk", Kind: module.Text},
				{Name: "customer_bin", Kind: module.Text},
				{Name: "customer_name_ru", Kind: module.Text},
				{Name: "customer_name_kk", Kind: module.Text},
				{Name: "customer_region_id", Kind: module.Integer},
				{Name: "published_at", Kind: module.Time},
				{Name: "application_deadline", Kind: module.Time},
				{Name: "status_id", Kind: module.Integer},
				{Name: "status_ru", Kind: module.Text},
				{Name: "status_kk", Kind: module.Text},
				{Name: "total_sum", Kind: module.Number},
			},
		},
		{
			Name: "active_tender_items", Region: "customer_region_id", Key: []string{"tender_id", "ordinal"},
			Columns: []module.Column{
				{Name: "tender_id", Kind: module.Integer},
				{Name: "ordinal", Kind: module.Integer},
				{Name: "id", Kind: module.Integer},
				{Name: "lot_id", Kind: module.Integer},
				{Name: "name_ru", Kind: module.Text},
				{Name: "name_kk", Kind: module.Text},
				{Name: "enstru_code", Kind: module.Text},
				{Name: "unit_code", Kind: module.Text},
				{Name: "quantity", Kind: module.Number},
				{Name: "amount", Kind: module.Number},
				{Name: "customer_region_id", Kind: module.Integer},
			},
		},
	},
}
