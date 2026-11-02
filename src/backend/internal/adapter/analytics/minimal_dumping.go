package analytics

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

// MinimalDumpingReads returns the minimal-dumping indicator's reads from the
// published analytics build.
func (c *Client) MinimalDumpingReads() *Table[analysis.MinimalDumpingContract] {
	return newTable(c, tableSpec[analysis.MinimalDumpingContract]{
		name:         "minimal_dumping",
		row:          minimalDumpingContract,
		clauses:      contractClauses,
		sort:         sortedBy(minimalDumpingSortable),
		tradeMethods: tradeMethodColumn,
		complete: completeDumpingNumbers(func(item *analysis.MinimalDumpingContract) *analysis.DumpingContractBase {
			return &item.DumpingContractBase
		}),
	})
}

// minimalDumpingSortable maps the API's sort fields to table columns.
var minimalDumpingSortable = map[string]string{
	"id":                 "id",
	"customer_bin":       "customer_bin",
	"supplier_bin":       "supplier_bin",
	"dumping_percentage": "dumping_percentage",
	"total_planned_sum":  "total_planned_sum",
	"total_contract_sum": "total_contract_sum",
	"year":               "year",
	"region_id":          "region_id",
}

func minimalDumpingContract(row record) analysis.MinimalDumpingContract {
	customerBIN, supplierBIN := row.text("customer_bin"), row.text("supplier_bin")
	return analysis.MinimalDumpingContract{DumpingContractBase: analysis.DumpingContractBase{
		ID:                row.integer("id"),
		DumpingPercentage: row.number("dumping_percentage"),
		TotalPlannedSum:   row.number("total_planned_sum"),
		TotalContractSum:  row.number("total_contract_sum"),
		FaktTradeName:     row.text("fakt_trade_name"),
		CustomerBIN:       customerBIN,
		SupplierBIN:       supplierBIN,
		RegionID:          int(row.integer("region_id")),
		Year:              int(row.integer("year")),
		CreatedAt:         contractCreatedAt(row),
		LastContractDate:  row.calendarDate("contract_date"),
		Customer:          company.Company{BIN: customerBIN, NameRu: row.text("customer_name")},
		Supplier:          company.Company{BIN: supplierBIN, NameRu: row.text("supplier_name")},
	}}
}
