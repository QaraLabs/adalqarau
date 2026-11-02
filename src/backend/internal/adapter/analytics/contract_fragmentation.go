package analytics

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	contractFragmentationTable          = "contract_fragmentation"
	contractFragmentationContractsTable = "contract_fragmentation_contracts"
	contractFragmentationPaymentsTable  = "contract_fragmentation_payments"
)

// ContractFragmentationReads serves the contract-fragmentation indicator's
// reads from the published analytics build.
type ContractFragmentationReads struct {
	client *Client
}

// ContractFragmentationReads returns the indicator's read adapter.
func (c *Client) ContractFragmentationReads() *ContractFragmentationReads {
	return &ContractFragmentationReads{client: c}
}

// contractFragmentationSortable maps the API's sort fields to table columns.
var contractFragmentationSortable = map[string]string{
	"id":             "id",
	"customer_bin":   "customer_bin",
	"supplier_bin":   "supplier_bin",
	"total_sum":      "total_sum",
	"months_count":   "months_count",
	"contract_count": "contract_count",
	"year":           "year",
	"region_id":      "region_id",
}

// List returns one page of groups, largest total first unless the filter
// sorts otherwise, or every matching group in identifier order when the
// filter asks for all of them. Groups come without their contracts.
func (r *ContractFragmentationReads) List(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractFragmentation, error) {
	where := contractFragmentationClauses(filter)
	if filter.IsFetchAll {
		var groups []analysis.ContractFragmentation
		err := r.client.export(ctx, &analyticsv1.ExportRequest{
			Table: contractFragmentationTable, Scope: scopeOf(filter.Regions), Where: where,
		}, func(row record) error {
			groups = append(groups, contractFragmentationGroup(row))
			return nil
		})
		return groups, err
	}

	orderBy := orderOf(filter.SortCriteria, contractFragmentationSortable)
	if orderBy == nil {
		orderBy = []*analyticsv1.Order{order("total_sum", true)}
	}
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: contractFragmentationTable, Scope: scopeOf(filter.Regions), Where: where, OrderBy: orderBy,
		Page: &analyticsv1.Page{Limit: uint32(max(filter.Limit, 0)), Offset: uint64(max(filter.Offset, 0))},
	})
	if err != nil {
		return nil, err
	}
	return contractFragmentationGroups(rows), nil
}

// ListExportBatch returns up to limit groups with an identifier greater than
// afterID, in identifier order.
func (r *ContractFragmentationReads) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.ContractFragmentation, error) {
	where := append(contractFragmentationClauses(filter),
		anyOf(condition("id", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{afterID})...)))
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: contractFragmentationTable, Scope: scopeOf(filter.Regions), Where: where,
		Page: &analyticsv1.Page{Limit: uint32(max(limit, 0))},
	})
	if err != nil {
		return nil, err
	}
	return contractFragmentationGroups(rows), nil
}

// Count returns the number of groups matching the filter.
func (r *ContractFragmentationReads) Count(ctx context.Context, filter export.GetIndicatorFilter) (int64, error) {
	page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table:     contractFragmentationTable,
		Scope:     scopeOf(filter.Regions),
		Where:     contractFragmentationClauses(filter),
		Page:      &analyticsv1.Page{},
		WithTotal: true,
	})
	if err != nil {
		return 0, err
	}
	return int64(page.total), nil
}

// Contracts returns the contracts of the given groups by group identifier,
// each with its payments, in contract and payment-day order. The sum bounds
// are not used, as in the PostgreSQL repository.
//
// The contracts of a page of groups can exceed one page of a query, so both
// tables are read as export streams.
func (r *ContractFragmentationReads) Contracts(
	ctx context.Context,
	ids []int64,
	_ float64,
	_ float64,
) (map[int64][]analysis.ContractFragmentationContract, error) {
	contractsByGroup := make(map[int64][]analysis.ContractFragmentationContract)
	if len(ids) == 0 {
		return contractsByGroup, nil
	}
	where := []*analyticsv1.Clause{anyOf(condition("group_id", analyticsv1.Operator_OPERATOR_IN, integerValues(ids)...))}

	type contractKey struct{ groupID, contractID int64 }
	payments := make(map[contractKey][]analysis.ContractFragmentationPayment)
	// All regions: the PostgreSQL query applies no region filter here. The
	// identifiers come from a list that was already read within the scope.
	err := r.client.export(ctx, &analyticsv1.ExportRequest{
		Table: contractFragmentationPaymentsTable, Scope: allRegions(), Where: where,
	}, func(row record) error {
		key := contractKey{row.integer("group_id"), row.integer("contract_id")}
		payments[key] = append(payments[key], analysis.ContractFragmentationPayment{
			PayDate: row.text("pay_date"),
			PaySum:  row.number("pay_sum"),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	err = r.client.export(ctx, &analyticsv1.ExportRequest{
		Table: contractFragmentationContractsTable, Scope: allRegions(), Where: where,
	}, func(row record) error {
		key := contractKey{row.integer("group_id"), row.integer("contract_id")}
		contractsByGroup[key.groupID] = append(contractsByGroup[key.groupID], analysis.ContractFragmentationContract{
			ID:                key.contractID,
			ContractNumberSys: row.text("contract_number_sys"),
			ContractDate:      row.text("contract_date"),
			ContractSum:       row.number("contract_sum"),
			FaktSum:           row.number("fakt_sum"),
			PaySum:            row.number("pay_sum"),
			PayDate:           row.text("pay_date"),
			Payments:          payments[key],
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return contractsByGroup, nil
}

// AvailableYears returns the years that have groups, newest first.
func (r *ContractFragmentationReads) AvailableYears(ctx context.Context) ([]int32, error) {
	rows, err := r.client.distinct(ctx, contractFragmentationTable, "year", true)
	if err != nil {
		return nil, err
	}
	years := make([]int32, 0, len(rows))
	for _, row := range rows {
		years = append(years, int32(row.integer("year")))
	}
	return years, nil
}

// AvailableTradeMethods returns the direct-award trade methods the indicator
// is defined over. It is the indicator's definition, not a read.
func (r *ContractFragmentationReads) AvailableTradeMethods(context.Context) ([]string, error) {
	return indicatormodel.DirectAwardTradeMethods(), nil
}

// LastUpdatedAt returns when the build serving the indicator was published,
// or nil when nothing has been published yet.
func (r *ContractFragmentationReads) LastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return r.client.publishedAt(ctx)
}

// contractFragmentationClauses converts the filter. Regions are not
// conditions: they travel in the scope.
func contractFragmentationClauses(filter export.GetIndicatorFilter) []*analyticsv1.Clause {
	in, contains, startsWith := analyticsv1.Operator_OPERATOR_IN, analyticsv1.Operator_OPERATOR_CONTAINS, analyticsv1.Operator_OPERATOR_STARTS_WITH
	hasAny := analyticsv1.Operator_OPERATOR_HAS_ANY
	var clauses []*analyticsv1.Clause

	if filter.ExactID != nil {
		clauses = append(clauses, anyOf(condition("id", in, integerValues([]int64{*filter.ExactID})...)))
	}
	years := filter.Years
	if len(years) == 0 && filter.Year > 0 {
		years = []int32{filter.Year}
	}
	if len(years) > 0 {
		clauses = append(clauses, anyOf(condition("year", in, integerValues(years)...)))
	}
	if len(filter.Months) > 0 {
		// A group matches a month that falls inside its block.
		clauses = append(clauses, anyOf(condition("block_months", hasAny, integerValues(filter.Months)...)))
	}
	tradeMethods := filter.TradeMethods
	if len(tradeMethods) == 0 && filter.FaktTradeMethod != "" {
		tradeMethods = []string{filter.FaktTradeMethod}
	}
	if len(tradeMethods) > 0 {
		clauses = append(clauses, anyOf(condition("fakt_trade_name", in, textValues(tradeMethods...)...)))
	}
	if filter.TruCode != "" {
		clauses = append(clauses, anyOf(condition("ref_enstru_code", startsWith, textValues(filter.TruCode)...)))
	}

	search := filter.SearchText
	// A company is matched by a part of its BIN or of either of its names.
	if customer := contractFragmentationFirst(search.CustomerBIN, search.Customer); customer != "" {
		clauses = append(clauses, anyOf(
			condition("customer_bin", contains, textValues(customer)...),
			condition("customer_name", contains, textValues(customer)...),
			condition("customer_full_name", contains, textValues(customer)...),
		))
	}
	if supplier := contractFragmentationFirst(search.SupplierBIN, search.Supplier); supplier != "" {
		clauses = append(clauses, anyOf(
			condition("supplier_bin", contains, textValues(supplier)...),
			condition("supplier_name", contains, textValues(supplier)...),
			condition("supplier_full_name", contains, textValues(supplier)...),
		))
	}
	if id := contractFragmentationFirst(search.ContractID, search.ID); id != "" {
		// The text is a prefix of the group's identifier or of the identifier
		// of one of its contracts.
		clauses = append(clauses, anyOf(
			condition("id", startsWith, textValues(id)...),
			condition("contract_ids", startsWith, textValues(id)...),
		))
	}
	if search.TenderID != "" {
		// A tender of one of the group's contracts is matched by a prefix of
		// its announcement number or, when the text is a number, by its exact
		// identifier.
		alternatives := []*analyticsv1.Condition{
			condition("trd_buy_numbers_anno", startsWith, textValues(search.TenderID)...),
		}
		if tenderID, err := strconv.ParseInt(search.TenderID, 10, 64); err == nil {
			alternatives = append(alternatives, condition("trd_buy_ids", hasAny, integerValues([]int64{tenderID})...))
		}
		clauses = append(clauses, anyOf(alternatives...))
	}
	return clauses
}

func contractFragmentationFirst(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func contractFragmentationGroups(rows []record) []analysis.ContractFragmentation {
	groups := make([]analysis.ContractFragmentation, 0, len(rows))
	for _, row := range rows {
		groups = append(groups, contractFragmentationGroup(row))
	}
	return groups
}

func contractFragmentationGroup(row record) analysis.ContractFragmentation {
	// Only the months that have payments carry a sum.
	monthSums := make(map[int32]float64)
	for month := int32(1); month <= 12; month++ {
		if column := fmt.Sprintf("month_sum_%02d", month); row.has(column) {
			monthSums[month] = row.number(column)
		}
	}
	return analysis.ContractFragmentation{
		ID:                 row.integer("id"),
		CustomerBIN:        row.text("customer_bin"),
		SupplierBIN:        row.text("supplier_bin"),
		RefEnstruCode:      row.text("ref_enstru_code"),
		RefEnstruName:      contractFragmentationOptional(row, "ref_enstru_name"),
		RefEnstruDesc:      contractFragmentationOptional(row, "ref_enstru_desc"),
		RefEnstruExtraDesc: contractFragmentationOptional(row, "ref_enstru_extra_desc"),
		FaktTradeName:      row.text("fakt_trade_name"),
		RegionID:           int32(row.integer("region_id")),
		Year:               int32(row.integer("year")),
		MonthStart:         int32(row.integer("month_start")),
		MonthEnd:           int32(row.integer("month_end")),
		TotalSum:           row.number("total_sum"),
		AvgMonthSum:        row.number("avg_month_sum"),
		MonthsCount:        int32(row.integer("months_count")),
		ContractCount:      int32(row.integer("contract_count")),
		MonthSums:          monthSums,
	}
}

// contractFragmentationOptional returns a text column, or nil when it is
// empty: The analytics service stores a TRU code without a description as empty text.
func contractFragmentationOptional(row record, column string) *string {
	text := row.text(column)
	if text == "" {
		return nil
	}
	return &text
}
