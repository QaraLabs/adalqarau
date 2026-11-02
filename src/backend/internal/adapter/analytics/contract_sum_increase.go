package analytics

import (
	"context"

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
	*Table[analysis.ContractDiff]
}

// ContractSumIncreaseReads returns the indicator's read adapter.
func (c *Client) ContractSumIncreaseReads() *ContractSumIncreaseReads {
	return &ContractSumIncreaseReads{newTable(c, tableSpec[analysis.ContractDiff]{
		name:         contractSumIncreaseTable,
		row:          contractSumIncrease,
		clauses:      contractSumIncreaseClauses,
		sort:         sortedBy(contractSumIncreaseSortable),
		cursor:       "last_id",
		tradeMethods: tradeMethodColumn,
	})}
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
