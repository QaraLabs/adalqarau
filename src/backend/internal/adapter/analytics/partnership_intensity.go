package analytics

import (
	"context"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	partnershipIntensityTable          = "partnership_intensity"
	partnershipIntensityContractsTable = "partnership_intensity_contracts"

	// partnershipIntensityDefaultLimit is the page the PostgreSQL repository
	// serves when the filter has no limit.
	partnershipIntensityDefaultLimit = 20
)

// PartnershipIntensityReads serves the partnership-intensity indicator's
// reads from the published analytics build.
type PartnershipIntensityReads struct {
	client *Client
}

// PartnershipIntensityReads returns the indicator's read adapter.
func (c *Client) PartnershipIntensityReads() *PartnershipIntensityReads {
	return &PartnershipIntensityReads{client: c}
}

// List returns one page of pairs, or every matching pair when the filter
// asks for all of them, with the number of pairs matching the filter.
// Percentages are shares between 0 and 1, as the service expects.
func (r *PartnershipIntensityReads) List(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.CustomerSupplierPair, int64, error) {
	where := partnershipIntensityClauses(filter)
	orderBy := partnershipIntensityOrder(filter.SortCriteria)
	scope := scopeOf(filter.Regions)

	if filter.IsFetchAll {
		pairs := []analysis.CustomerSupplierPair{}
		err := r.client.export(ctx, &analyticsv1.ExportRequest{
			Table: partnershipIntensityTable, Scope: scope, Where: where, OrderBy: orderBy,
		}, func(row record) error {
			pairs = append(pairs, partnershipIntensityPair(row))
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
		return pairs, int64(len(pairs)), nil
	}

	total, err := r.client.partnershipIntensityCount(ctx, partnershipIntensityTable, scope, where)
	if err != nil {
		return nil, 0, err
	}
	limit := filter.Limit
	if limit < 1 {
		limit = partnershipIntensityDefaultLimit
	}
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: partnershipIntensityTable, Scope: scope, Where: where, OrderBy: orderBy,
		Page: &analyticsv1.Page{Limit: uint32(limit), Offset: uint64(max(filter.Offset, 0))},
	})
	if err != nil {
		return nil, 0, err
	}
	pairs := make([]analysis.CustomerSupplierPair, 0, len(rows))
	for _, row := range rows {
		pairs = append(pairs, partnershipIntensityPair(row))
	}
	return pairs, total, nil
}

// ListExportBatch returns up to limit pairs with an identifier greater than
// afterID, in identifier order, with percentages between 0 and 100.
func (r *PartnershipIntensityReads) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.CustomerSupplierPair, error) {
	where := append(partnershipIntensityClauses(filter),
		anyOf(condition("id", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{afterID})...)))
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: partnershipIntensityTable,
		Scope: scopeOf(filter.Regions),
		Where: where,
		// The table's key is not the identifier, so the order is explicit.
		OrderBy: []*analyticsv1.Order{order("id", false)},
		Page:    &analyticsv1.Page{Limit: uint32(max(limit, 0))},
	})
	if err != nil {
		return nil, err
	}
	pairs := make([]analysis.CustomerSupplierPair, 0, len(rows))
	for _, row := range rows {
		pair := partnershipIntensityPair(row)
		pair.CustomerPercentage *= 100
		pair.SupplierPercentage *= 100
		pairs = append(pairs, pair)
	}
	return pairs, nil
}

// GetAvailableYears returns the years that have pairs, newest first.
func (r *PartnershipIntensityReads) GetAvailableYears(ctx context.Context) ([]int32, error) {
	rows, err := r.client.distinct(ctx, partnershipIntensityTable, "year", true)
	if err != nil {
		return nil, err
	}
	years := make([]int32, 0, len(rows))
	for _, row := range rows {
		years = append(years, int32(row.integer("year")))
	}
	return years, nil
}

// GetPartnershipContracts returns one page of the original contracts between
// a customer and a supplier in a year, newest first, with their number. It
// lists contracts of reported pairs only, and every original contract of
// such a pair, also those the pair's count leaves out.
func (r *PartnershipIntensityReads) GetPartnershipContracts(
	ctx context.Context,
	customerBIN string,
	supplierBIN string,
	year int32,
	regions []int32,
	limit int32,
	offset int32,
) ([]contract.Contract, int64, error) {
	in := analyticsv1.Operator_OPERATOR_IN
	scope := scopeOf(region.FromInt32s(regions))
	where := []*analyticsv1.Clause{
		anyOf(condition("customer_bin", in, textValues(customerBIN)...)),
		anyOf(condition("supplier_bin", in, textValues(supplierBIN)...)),
		anyOf(condition("year", in, integerValues([]int32{year})...)),
	}
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   partnershipIntensityContractsTable,
		Scope:   scope,
		Where:   where,
		OrderBy: []*analyticsv1.Order{order("crdate", true), order("id", true)},
		Page:    &analyticsv1.Page{Limit: uint32(max(limit, 0)), Offset: uint64(max(offset, 0))},
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.client.partnershipIntensityCount(ctx, partnershipIntensityContractsTable, scope, where)
	if err != nil {
		return nil, 0, err
	}
	contracts := make([]contract.Contract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, contract.Contract{
			ID:             row.integer("id"),
			ContractSum:    row.number("contract_sum"),
			FaktSum:        row.number("fakt_sum"),
			RootID:         row.integer("root_id"),
			ParentID:       row.integer("parent_id"),
			CustomerBIN:    row.text("customer_bin"),
			SupplierBIN:    row.text("supplier_bin"),
			CrDate:         partnershipIntensityDate(row, "crdate"),
			LastUpdateDate: partnershipIntensityDate(row, "last_update_date"),
			FinYear:        int(row.integer("year")),
			FaktTradeName:  row.text("fakt_trade_name"),
		})
	}
	return contracts, total, nil
}

// GetLastUpdatedAt returns when the build serving the indicator was
// published, or nil when nothing has been published yet.
func (r *PartnershipIntensityReads) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return r.client.publishedAt(ctx)
}

// partnershipIntensityCount returns the number of rows of a table matching
// the conditions.
func (c *Client) partnershipIntensityCount(
	ctx context.Context,
	table string,
	scope *analyticsv1.Scope,
	where []*analyticsv1.Clause,
) (int64, error) {
	page, err := c.query(ctx, &analyticsv1.QueryRequest{
		Table: table, Scope: scope, Where: where, Page: &analyticsv1.Page{}, WithTotal: true,
	})
	if err != nil {
		return 0, err
	}
	return int64(page.total), nil
}

// partnershipIntensityClauses converts the filter. Regions are not
// conditions: they travel in the scope.
func partnershipIntensityClauses(filter export.GetIndicatorFilter) []*analyticsv1.Clause {
	in, contains := analyticsv1.Operator_OPERATOR_IN, analyticsv1.Operator_OPERATOR_CONTAINS
	search := filter.SearchText

	var clauses []*analyticsv1.Clause
	years := filter.Years
	if len(years) == 0 && filter.Year > 0 {
		years = []int32{filter.Year}
	}
	if len(years) > 0 {
		clauses = append(clauses, anyOf(condition("year", in, integerValues(years)...)))
	}
	// A company is matched by a part of its BIN or of its name.
	if customer := partnershipIntensityFirst(search.CustomerBIN, search.Customer); customer != "" {
		clauses = append(clauses, anyOf(
			condition("customer_bin", contains, textValues(customer)...),
			condition("customer_name", contains, textValues(customer)...),
		))
	}
	if supplier := partnershipIntensityFirst(search.SupplierBIN, search.Supplier); supplier != "" {
		clauses = append(clauses, anyOf(
			condition("supplier_bin", contains, textValues(supplier)...),
			condition("supplier_name", contains, textValues(supplier)...),
		))
	}
	// A pair is matched by the first digits of its identifier.
	if id := strings.TrimSpace(search.ID); id != "" {
		clauses = append(clauses, anyOf(condition("id", analyticsv1.Operator_OPERATOR_STARTS_WITH, textValues(id)...)))
	}
	return clauses
}

// partnershipIntensityOrder converts the first sort criterion the way the
// PostgreSQL repository reads it: by the field name the criterion mentions.
// Ties are broken by the customer's share, largest first, and then by the
// identifier. The identifier is always named: it is not the table's key.
func partnershipIntensityOrder(criteria []string) []*analyticsv1.Order {
	byShare := []*analyticsv1.Order{order("customer_percentage", true), order("id", false)}
	if len(criteria) == 0 {
		return byShare
	}
	criterion := strings.ToLower(criteria[0])
	ascending := strings.Contains(criterion, " asc")
	mentions := func(parts ...string) bool {
		for _, part := range parts {
			if strings.Contains(criterion, part) {
				return true
			}
		}
		return false
	}

	var column string
	switch {
	case mentions("case when customer_bin"):
		// Pairs missing a BIN last. Only the ascending form moves them;
		// descending is the default order.
		if !ascending {
			return byShare
		}
		column = "missing_bins"
	case mentions("supplier_percentage"):
		column = "supplier_percentage"
	case mentions("customer_percentage"):
		return []*analyticsv1.Order{order("customer_percentage", !ascending), order("id", false)}
	case mentions("contract_count", " count", "csp.count"):
		column = "count"
	case mentions("customer_bin"):
		column = "customer_bin"
	case mentions("supplier_bin"):
		column = "supplier_bin"
	case mentions("region_id"):
		column = "region_id"
	case mentions("year"):
		column = "year"
	case mentions("id"):
		return []*analyticsv1.Order{order("id", !ascending)}
	default:
		return byShare
	}
	return append([]*analyticsv1.Order{order(column, !ascending)}, byShare...)
}

func partnershipIntensityFirst(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}

func partnershipIntensityPair(row record) analysis.CustomerSupplierPair {
	return analysis.CustomerSupplierPair{
		ID:                 row.integer("id"),
		CustomerBIN:        row.text("customer_bin"),
		SupplierBIN:        row.text("supplier_bin"),
		Count:              int(row.integer("count")),
		CustomerPercentage: row.number("customer_percentage"),
		SupplierPercentage: row.number("supplier_percentage"),
		Year:               int32(row.integer("year")),
		RegionID:           int32(row.integer("region_id")),
	}
}

// partnershipIntensityDate returns a time column as a date in Kazakhstan,
// or an empty text when the row has none.
func partnershipIntensityDate(row record, column string) string {
	if date := row.calendarDate(column); date != nil {
		return *date
	}
	return ""
}
