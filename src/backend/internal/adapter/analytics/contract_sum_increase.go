package analytics

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	contractSumIncreaseTable          = "contract_sum_increase"
	contractSumIncreaseContractsTable = "contract_sum_increase_contracts"
)

// ContractSumIncreaseReads serves the contract-sum-increase indicator's reads
// from the published analytics build.
//
// A row is identified by its final contract: The analytics service has no surrogate row
// number, so the identifier the API shows, searches, sorts, and pages exports
// by is last_id.
type ContractSumIncreaseReads struct {
	client *Client
}

// ContractSumIncreaseReads returns the indicator's read adapter.
func (c *Client) ContractSumIncreaseReads() *ContractSumIncreaseReads {
	return &ContractSumIncreaseReads{client: c}
}

// contractSumIncreaseSortable maps the API's sort fields to table columns.
var contractSumIncreaseSortable = map[string]string{
	"id":                        "last_id",
	"first_id":                  "first_id",
	"last_id":                   "last_id",
	"customer_bin":              "customer_bin",
	"supplier_bin":              "supplier_bin",
	"contract_sum_diff_percent": "contract_sum_diff_percent",
	"year":                      "year",
	"region_id":                 "region_id",
}

// contractSumIncreaseByRootColumns are the columns the chain view of one
// original contract reads.
var contractSumIncreaseByRootColumns = []string{
	"last_id", "first_id", "contract_sum_diff_percent", "fakt_trade_name",
	"customer_bin", "supplier_bin", "contract_count", "region_id", "year",
}

// List returns one page of amendment chains, or every matching chain in
// identifier order when the filter asks for all of them.
func (r *ContractSumIncreaseReads) List(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractDiff, error) {
	where := contractSumIncreaseClauses(filter)
	if filter.IsFetchAll {
		var diffs []analysis.ContractDiff
		err := r.client.export(ctx, &analyticsv1.ExportRequest{
			Table: contractSumIncreaseTable, Scope: scopeOf(filter.Regions), Where: where,
		}, func(row record) error {
			diffs = append(diffs, contractSumIncrease(row))
			return nil
		})
		return diffs, err
	}

	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   contractSumIncreaseTable,
		Scope:   scopeOf(filter.Regions),
		Where:   where,
		OrderBy: orderOf(filter.SortCriteria, contractSumIncreaseSortable),
		Page:    &analyticsv1.Page{Limit: uint32(max(filter.Limit, 0)), Offset: uint64(max(filter.Offset, 0))},
	})
	if err != nil {
		return nil, err
	}
	return contractSumIncreases(rows), nil
}

// ListExportBatch returns up to limit chains with an identifier greater than
// afterID, in identifier order. The identifier is last_id, the table's key,
// so the cursor a caller takes from the last row continues the same order.
func (r *ContractSumIncreaseReads) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.ContractDiff, error) {
	where := append(contractSumIncreaseClauses(filter),
		anyOf(condition("last_id", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{afterID})...)))
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: contractSumIncreaseTable,
		Scope: scopeOf(filter.Regions),
		Where: where,
		Page:  &analyticsv1.Page{Limit: uint32(max(limit, 0))},
	})
	if err != nil {
		return nil, err
	}
	return contractSumIncreases(rows), nil
}

// Count returns the number of chains matching the filter.
func (r *ContractSumIncreaseReads) Count(ctx context.Context, filter export.GetIndicatorFilter) (int64, error) {
	page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table:     contractSumIncreaseTable,
		Scope:     scopeOf(filter.Regions),
		Where:     contractSumIncreaseClauses(filter),
		Page:      &analyticsv1.Page{},
		WithTotal: true,
	})
	if err != nil {
		return 0, err
	}
	return int64(page.total), nil
}

// GetByRootID returns the chain of one original contract, or nil when the
// contract has none. An original contract amended along several branches has
// one row per final contract; the one with the lowest last_id is returned.
func (r *ContractSumIncreaseReads) GetByRootID(ctx context.Context, rootContractID int64) (*analysis.ContractDiff, error) {
	scope, err := callerScope(ctx)
	if err != nil {
		return nil, err
	}
	page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table:   contractSumIncreaseTable,
		Scope:   scope,
		Where:   []*analyticsv1.Clause{contractSumIncreaseEquals("first_id", rootContractID)},
		Columns: contractSumIncreaseByRootColumns,
		Page:    &analyticsv1.Page{Limit: 1},
	})
	if err != nil {
		return nil, err
	}
	if len(page.records) == 0 {
		return nil, nil
	}
	diff := contractSumIncrease(page.records[0])
	return &diff, nil
}

// ContractsByRootID returns every contract of the chain of one original
// contract, in contract identifier order.
func (r *ContractSumIncreaseReads) ContractsByRootID(ctx context.Context, rootContractID int64) ([]contract.Contract, error) {
	scope, err := callerScope(ctx)
	if err != nil {
		return nil, err
	}
	var contracts []contract.Contract
	err = r.client.export(ctx, &analyticsv1.ExportRequest{
		Table: contractSumIncreaseContractsTable,
		Scope: scope,
		Where: []*analyticsv1.Clause{contractSumIncreaseEquals("root_id", rootContractID)},
	}, func(row record) error {
		contracts = append(contracts, contract.Contract{
			ID:             row.integer("contract_id"),
			ContractSum:    row.number("contract_sum"),
			FaktSum:        row.number("fakt_sum"),
			RootID:         row.integer("root_id"),
			ParentID:       row.integer("parent_id"),
			CustomerBIN:    row.text("customer_bin"),
			SupplierBIN:    row.text("supplier_bin"),
			CrDate:         contractSumIncreaseDate(row, "crdate"),
			LastUpdateDate: contractSumIncreaseDate(row, "last_update_date"),
			FinYear:        int(row.integer("fin_year")),
		})
		return nil
	})
	return contracts, err
}

// AvailableYears returns the financial years present in the indicator,
// newest first.
func (r *ContractSumIncreaseReads) AvailableYears(ctx context.Context) ([]int32, error) {
	rows, err := r.client.distinct(ctx, contractSumIncreaseTable, "year", true)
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
func (r *ContractSumIncreaseReads) AvailableTradeMethods(ctx context.Context) ([]string, error) {
	rows, err := r.client.distinct(ctx, contractSumIncreaseTable, "fakt_trade_name", false)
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
func (r *ContractSumIncreaseReads) LastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return r.client.publishedAt(ctx)
}

// contractSumIncreaseClauses converts the filter. The table lacks two columns
// the shared contract filter expects, so those parts are built here: the
// month is that of the final contract (last_contract_date), and identifiers
// are contract identifiers of the chain rather than an "id" column.
func contractSumIncreaseClauses(filter export.GetIndicatorFilter) []*analyticsv1.Clause {
	months, search := filter.Months, filter.SearchText
	filter.Months = nil
	filter.SearchText.ID, filter.SearchText.ContractID = "", ""
	clauses := contractClauses(filter)

	if len(months) > 0 {
		clauses = append(clauses,
			anyOf(condition("last_contract_date", analyticsv1.Operator_OPERATOR_MONTH_IN, integerValues(months)...)))
	}
	startsWith := analyticsv1.Operator_OPERATOR_STARTS_WITH
	switch {
	case search.ContractID != "":
		// A contract is found at either end of its chain.
		clauses = append(clauses, anyOf(
			condition("last_id", startsWith, textValues(search.ContractID)...),
			condition("first_id", startsWith, textValues(search.ContractID)...),
		))
	case search.ID != "":
		clauses = append(clauses, anyOf(condition("last_id", startsWith, textValues(search.ID)...)))
	}
	return clauses
}

func contractSumIncreaseEquals(column string, value int64) *analyticsv1.Clause {
	return anyOf(condition(column, analyticsv1.Operator_OPERATOR_IN, integerValues([]int64{value})...))
}

func contractSumIncreases(rows []record) []analysis.ContractDiff {
	diffs := make([]analysis.ContractDiff, 0, len(rows))
	for _, row := range rows {
		diffs = append(diffs, contractSumIncrease(row))
	}
	return diffs
}

func contractSumIncrease(row record) analysis.ContractDiff {
	return analysis.ContractDiff{
		ID:                     row.integer("last_id"),
		LastID:                 row.integer("last_id"),
		FirstID:                row.integer("first_id"),
		ContractSumDiffPercent: contractSumIncreaseNumber(row, "contract_sum_diff_percent"),
		FaktTradeName:          row.text("fakt_trade_name"),
		CustomerBIN:            row.text("customer_bin"),
		SupplierBIN:            row.text("supplier_bin"),
		ContractCount:          int(row.integer("contract_count")),
		FirstContractSum:       contractSumIncreaseNumber(row, "first_contract_sum"),
		LastContractSum:        contractSumIncreaseNumber(row, "last_contract_sum"),
		RegionID:               int32(row.integer("region_id")),
		Year:                   int32(row.integer("year")),
		LastContractDate:       row.calendarDate("last_contract_date"),
	}
}

// contractSumIncreaseNumber returns a number column, or nil when the row has
// no value for it.
func contractSumIncreaseNumber(row record, column string) *float64 {
	if !row.has(column) {
		return nil
	}
	value := row.number(column)
	return &value
}

// contractSumIncreaseDate returns a time column as a date in Kazakhstan, or
// an empty string when the row has none.
func contractSumIncreaseDate(row record, column string) string {
	if date := row.calendarDate(column); date != nil {
		return *date
	}
	return ""
}
