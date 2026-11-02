package analytics

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const minimalDumpingTable = "minimal_dumping"

// MinimalDumpingReads serves the minimal-dumping indicator's reads from the
// published analytics build.
type MinimalDumpingReads struct {
	client *Client
}

// MinimalDumpingReads returns the indicator's read adapter.
func (c *Client) MinimalDumpingReads() *MinimalDumpingReads {
	return &MinimalDumpingReads{client: c}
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

// List returns one page of contracts, or every matching contract in
// identifier order when the filter asks for all of them.
func (r *MinimalDumpingReads) List(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.MinimalDumpingContract, error) {
	where := contractClauses(filter)
	if filter.IsFetchAll {
		var contracts []analysis.MinimalDumpingContract
		err := r.client.export(ctx, &analyticsv1.ExportRequest{
			Table: minimalDumpingTable, Scope: scopeOf(filter.Regions), Where: where,
		}, func(row record) error {
			contracts = append(contracts, minimalDumpingContract(row))
			return nil
		})
		return contracts, err
	}

	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   minimalDumpingTable,
		Scope:   scopeOf(filter.Regions),
		Where:   where,
		OrderBy: orderOf(filter.SortCriteria, minimalDumpingSortable),
		Page:    &analyticsv1.Page{Limit: uint32(max(filter.Limit, 0)), Offset: uint64(max(filter.Offset, 0))},
	})
	if err != nil {
		return nil, err
	}
	return minimalDumpingContracts(rows), nil
}

// ListExportBatch returns up to limit contracts with an identifier greater
// than afterID, in identifier order.
func (r *MinimalDumpingReads) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.MinimalDumpingContract, error) {
	where := append(contractClauses(filter),
		anyOf(condition("id", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{afterID})...)))
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: minimalDumpingTable,
		Scope: scopeOf(filter.Regions),
		Where: where,
		Page:  &analyticsv1.Page{Limit: uint32(max(limit, 0))},
	})
	if err != nil {
		return nil, err
	}
	return minimalDumpingContracts(rows), nil
}

// Count returns the number of contracts matching the filter.
func (r *MinimalDumpingReads) Count(ctx context.Context, filter export.GetIndicatorFilter) (int64, error) {
	page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table:     minimalDumpingTable,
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
func (r *MinimalDumpingReads) AvailableYears(ctx context.Context) ([]int32, error) {
	rows, err := r.client.distinct(ctx, minimalDumpingTable, "year", true)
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
func (r *MinimalDumpingReads) AvailableTradeMethods(ctx context.Context) ([]string, error) {
	rows, err := r.client.distinct(ctx, minimalDumpingTable, "fakt_trade_name", false)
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
func (r *MinimalDumpingReads) LastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return r.client.publishedAt(ctx)
}

func minimalDumpingContracts(rows []record) []analysis.MinimalDumpingContract {
	contracts := make([]analysis.MinimalDumpingContract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, minimalDumpingContract(row))
	}
	return contracts
}

// minimalDumpingContract maps one row. CreatedAt stays zero: the table does
// not record when a row first appeared.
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
		LastContractDate:  row.calendarDate("contract_date"),
		Customer:          company.Company{BIN: customerBIN, NameRu: row.text("customer_name")},
		Supplier:          company.Company{BIN: supplierBIN, NameRu: row.text("supplier_name")},
	}}
}
