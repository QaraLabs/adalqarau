package analytics

import (
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// SuperDumpingReads returns the super-dumping indicator's reads from the
// published analytics build.
func (c *Client) SuperDumpingReads() *Table[analysis.DumpingContract] {
	return newTable(c, tableSpec[analysis.DumpingContract]{
		name:         "super_dumping",
		row:          dumpingContract,
		clauses:      contractClauses,
		sort:         sortedBy(superDumpingSortable),
		tradeMethods: tradeMethodColumn,
	})
}

// superDumpingSortable maps the API's sort fields to table columns.
var superDumpingSortable = map[string]string{
	"id":                 "id",
	"customer_bin":       "customer_bin",
	"supplier_bin":       "supplier_bin",
	"dumping_percentage": "dumping_percentage",
	"total_planned_sum":  "total_planned_sum",
	"total_contract_sum": "total_contract_sum",
	"year":               "year",
	"region_id":          "region_id",
}

func dumpingContract(row record) analysis.DumpingContract {
	return analysis.DumpingContract{DumpingContractBase: analysis.DumpingContractBase{
		ID:                row.integer("id"),
		DumpingPercentage: row.number("dumping_percentage"),
		TotalPlannedSum:   row.number("total_planned_sum"),
		TotalContractSum:  row.number("total_contract_sum"),
		FaktTradeName:     row.text("fakt_trade_name"),
		CustomerBIN:       row.text("customer_bin"),
		SupplierBIN:       row.text("supplier_bin"),
		RegionID:          int(row.integer("region_id")),
		Year:              int(row.integer("year")),
		LastContractDate:  row.calendarDate("contract_date"),
	}}
}

// contractClauses converts the filter shared by contract-level indicator
// lists. The table must have the columns year, contract_date,
// fakt_trade_name, customer_bin, customer_name, supplier_bin, supplier_name,
// id, trd_buy_id, and trd_buy_number_anno. Regions are not conditions: they
// travel in the scope.
func contractClauses(filter export.GetIndicatorFilter) []*analyticsv1.Clause {
	in, contains, startsWith := analyticsv1.Operator_OPERATOR_IN, analyticsv1.Operator_OPERATOR_CONTAINS, analyticsv1.Operator_OPERATOR_STARTS_WITH
	var clauses []*analyticsv1.Clause

	if len(filter.Years) > 0 {
		clauses = append(clauses, anyOf(condition("year", in, integerValues(filter.Years)...)))
	}
	if len(filter.Months) > 0 {
		clauses = append(clauses, anyOf(condition("contract_date", analyticsv1.Operator_OPERATOR_MONTH_IN, integerValues(filter.Months)...)))
	}
	if len(filter.TradeMethods) > 0 {
		clauses = append(clauses, anyOf(condition("fakt_trade_name", in, textValues(filter.TradeMethods...)...)))
	}

	search := filter.SearchText
	if search.Customer != "" {
		clauses = append(clauses, anyOf(
			condition("customer_bin", contains, textValues(search.Customer)...),
			condition("customer_name", contains, textValues(search.Customer)...),
		))
	}
	if search.Supplier != "" {
		clauses = append(clauses, anyOf(
			condition("supplier_bin", contains, textValues(search.Supplier)...),
			condition("supplier_name", contains, textValues(search.Supplier)...),
		))
	}
	if search.CustomerBIN != "" {
		clauses = append(clauses, anyOf(condition("customer_bin", contains, textValues(search.CustomerBIN)...)))
	}
	if search.SupplierBIN != "" {
		clauses = append(clauses, anyOf(condition("supplier_bin", contains, textValues(search.SupplierBIN)...)))
	}
	idSearch := search.ContractID
	if idSearch == "" {
		idSearch = search.ID
	}
	if idSearch != "" {
		clauses = append(clauses, anyOf(condition("id", startsWith, textValues(idSearch)...)))
	}
	if search.TenderID != "" {
		// A tender is matched by a prefix of its announcement number or, when
		// the text is a number, by its exact identifier.
		alternatives := []*analyticsv1.Condition{
			condition("trd_buy_number_anno", startsWith, textValues(search.TenderID)...),
		}
		if tenderID, err := strconv.ParseInt(search.TenderID, 10, 64); err == nil {
			alternatives = append(alternatives, condition("trd_buy_id", in, integerValues([]int64{tenderID})...))
		}
		clauses = append(clauses, anyOf(alternatives...))
	}
	return clauses
}
