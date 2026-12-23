// Package sharedsuppliercontacts declares the shared-supplier-contacts
// indicator: suppliers that share an email, phone number, web domain, or
// legal address with a few other suppliers.
package sharedsuppliercontacts

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

// signalColumns describe a signal. They are repeated on every dimension row.
var signalColumns = []module.Column{
	{Name: "id", Kind: module.Integer},
	{Name: "evidence_key", Kind: module.Text},
	{Name: "supplier_bin", Kind: module.Text},
	{Name: "supplier_name", Kind: module.Text},
	{Name: "contact_type", Kind: module.Text},
	{Name: "group_size", Kind: module.Integer},
	{Name: "supplier_bins", Kind: module.Texts},
	{Name: "supplier_names", Kind: module.Texts},
}

// Module is the shared-supplier-contacts indicator.
var Module = module.Module{
	Name: "shared_supplier_contacts",
	SQL:  stepSQL,
	Tables: []module.Table{
		{
			// One row per supplier and shared contact. A signal belongs to no
			// region, so this table needs an all-regions scope; regional
			// reads use the dimensions.
			Name:     "shared_supplier_contacts",
			Key:      []string{"evidence_key"},
			UniqueID: "id",
			Columns:  signalColumns,
		},
		{
			// One row per signal, financial year, and region in which the
			// signal's suppliers hold root contracts.
			Name:   "shared_supplier_contact_dimensions",
			Region: "region_id",
			Key:    []string{"evidence_key", "year", "region_id"},
			Columns: append(append([]module.Column{}, signalColumns...),
				module.Column{Name: "year", Kind: module.Integer},
				module.Column{Name: "region_id", Kind: module.Integer},
				// Whether the signal's own supplier holds one of the
				// contracts, and not only other members of its group. The
				// overview counts a signal in these years and regions.
				module.Column{Name: "supplier_present", Kind: module.Flag},
				module.Column{Name: "contract_ids", Kind: module.Integers},
				module.Column{Name: "trade_methods", Kind: module.Texts},
				module.Column{Name: "months", Kind: module.Integers},
				module.Column{Name: "method_months", Kind: module.Texts},
				module.Column{Name: "trd_buy_ids", Kind: module.Integers},
				module.Column{Name: "trd_buy_number_annos", Kind: module.Texts},
			),
		},
	},
}
