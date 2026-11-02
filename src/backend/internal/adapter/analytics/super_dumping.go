package analytics

import (
	"context"
	"strconv"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

const superDumpingTable = "super_dumping"

// SuperDumpingReads serves the super-dumping indicator's reads from the
// published analytics build.
type SuperDumpingReads struct {
	client *Client
}

// SuperDumpingReads returns the indicator's read adapter.
func (c *Client) SuperDumpingReads() *SuperDumpingReads {
	return &SuperDumpingReads{client: c}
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

// List returns one page of contracts, or every matching contract when the
// filter asks for all of them.
func (r *SuperDumpingReads) List(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.DumpingContract, error) {
	where := contractClauses(filter)
	if filter.IsFetchAll {
		var contracts []analysis.DumpingContract
		err := r.client.export(ctx, &analyticsv1.ExportRequest{
			Table: superDumpingTable, Scope: scopeOf(filter.Regions), Where: where,
		}, func(row record) error {
			contracts = append(contracts, dumpingContract(row))
			return nil
		})
		return contracts, err
	}

	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   superDumpingTable,
		Scope:   scopeOf(filter.Regions),
		Where:   where,
		OrderBy: orderOf(filter.SortCriteria, superDumpingSortable),
		Page:    &analyticsv1.Page{Limit: uint32(max(filter.Limit, 0)), Offset: uint64(max(filter.Offset, 0))},
	})
	if err != nil {
		return nil, err
	}
	return dumpingContracts(rows), nil
}

// ListExportBatch returns up to limit contracts with an identifier greater
// than afterID, in identifier order.
func (r *SuperDumpingReads) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.DumpingContract, error) {
	where := append(contractClauses(filter),
		anyOf(condition("id", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{afterID})...)))
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: superDumpingTable,
		Scope: scopeOf(filter.Regions),
		Where: where,
		Page:  &analyticsv1.Page{Limit: uint32(max(limit, 0))},
	})
	if err != nil {
		return nil, err
	}
	return dumpingContracts(rows), nil
}

// Count returns the number of contracts matching the filter.
func (r *SuperDumpingReads) Count(ctx context.Context, filter export.GetIndicatorFilter) (int64, error) {
	page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table:     superDumpingTable,
		Scope:     scopeOf(filter.Regions),
		Where:     contractClauses(filter),
		Page:      &analyticsv1.Page{},
		WithTotal: true,
	})
	if err != nil {
		return 0, err
	}
	return int64(page.total), nil
}

// AvailableYears returns the financial years present in the indicator,
// newest first.
func (r *SuperDumpingReads) AvailableYears(ctx context.Context) ([]int32, error) {
	rows, err := r.client.distinct(ctx, superDumpingTable, "year", true)
	if err != nil {
		return nil, err
	}
	years := make([]int32, 0, len(rows))
	for _, row := range rows {
		years = append(years, int32(row.integer("year")))
	}
	return years, nil
}

// AvailableTradeMethods returns the trade method names present in the
// indicator, in alphabetical order.
func (r *SuperDumpingReads) AvailableTradeMethods(ctx context.Context) ([]string, error) {
	rows, err := r.client.distinct(ctx, superDumpingTable, "fakt_trade_name", false)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		if name := row.text("fakt_trade_name"); name != "" {
			names = append(names, name)
		}
	}
	return names, nil
}

// LastUpdatedAt returns when the build serving the indicator was published,
// or nil when nothing has been published yet.
func (r *SuperDumpingReads) LastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return r.client.publishedAt(ctx)
}

func dumpingContracts(rows []record) []analysis.DumpingContract {
	contracts := make([]analysis.DumpingContract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, dumpingContract(row))
	}
	return contracts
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

	years := filter.Years
	if len(years) == 0 && filter.Year > 0 {
		years = []int32{filter.Year}
	}
	if len(years) > 0 {
		clauses = append(clauses, anyOf(condition("year", in, integerValues(years)...)))
	}
	if len(filter.Months) > 0 {
		clauses = append(clauses, anyOf(condition("contract_date", analyticsv1.Operator_OPERATOR_MONTH_IN, integerValues(filter.Months)...)))
	}
	tradeMethods := filter.TradeMethods
	if len(tradeMethods) == 0 && filter.FaktTradeMethod != "" {
		tradeMethods = []string{filter.FaktTradeMethod}
	}
	if len(tradeMethods) > 0 {
		clauses = append(clauses, anyOf(condition("fakt_trade_name", in, textValues(tradeMethods...)...)))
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

// orderOf converts the API's sort criteria using the first one whose field
// the table can sort by.
func orderOf(criteria []string, sortable map[string]string) []*analyticsv1.Order {
	field, ascending := sqlcutil.SelectSort(criteria, sortable)
	if field == nil {
		return nil
	}
	direction := analyticsv1.SortDirection_SORT_DIRECTION_ASC
	if !*ascending {
		direction = analyticsv1.SortDirection_SORT_DIRECTION_DESC
	}
	return []*analyticsv1.Order{{Column: *field, Direction: direction}}
}
