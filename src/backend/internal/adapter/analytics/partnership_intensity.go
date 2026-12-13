package analytics

import (
	"context"
	"strings"

	"golang.org/x/sync/errgroup"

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
	*Table[analysis.CustomerSupplierPair]
}

// PartnershipIntensityReads returns the indicator's read adapter. Lists carry
// percentages as shares between 0 and 1, as the service expects. The table's
// key is not the identifier, so complete lists keep the list's order and
// batches ask for identifier order. The table does not record trade methods.
func (c *Client) PartnershipIntensityReads() *PartnershipIntensityReads {
	return &PartnershipIntensityReads{newTable(c, tableSpec[analysis.CustomerSupplierPair]{
		name:           partnershipIntensityTable,
		row:            partnershipIntensityPair,
		clauses:        partnershipIntensityClauses,
		sort:           partnershipIntensityOrder,
		exportSort:     partnershipIntensityOrder,
		cursorIsNotKey: true,
		defaultLimit:   partnershipIntensityDefaultLimit,
	})}
}

// ListExportBatch returns up to limit pairs with an identifier greater than
// afterID, in identifier order, with percentages between 0 and 100.
func (r *PartnershipIntensityReads) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.CustomerSupplierPair, error) {
	pairs, err := r.Table.ListExportBatch(ctx, filter, afterID, limit)
	if err != nil {
		return nil, err
	}
	for position := range pairs {
		pairs[position].CustomerPercentage *= 100
		pairs[position].SupplierPercentage *= 100
	}
	return pairs, nil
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
	pageLimit := max(limit, 0)
	pageOffset := uint64(max(offset, 0))
	orderBy := []*analyticsv1.Order{order("crdate", true), order("id", true)}
	var (
		rows  []record
		total int64
	)
	if pageLimit > 0 && pageLimit <= maxPageSize {
		page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
			Table:     partnershipIntensityContractsTable,
			Scope:     scope,
			Where:     where,
			OrderBy:   orderBy,
			Page:      &analyticsv1.Page{Limit: uint32(pageLimit), Offset: pageOffset},
			WithTotal: true,
		})
		if err != nil {
			return nil, 0, err
		}
		rows, total = page.records, int64(page.total)
	} else {
		g, gctx := errgroup.WithContext(ctx)
		g.Go(func() error {
			var err error
			rows, err = r.client.queryRows(gctx, &analyticsv1.QueryRequest{
				Table:   partnershipIntensityContractsTable,
				Scope:   scope,
				Where:   where,
				OrderBy: orderBy,
				Page:    &analyticsv1.Page{Limit: uint32(pageLimit), Offset: pageOffset},
			})
			return err
		})
		g.Go(func() error {
			var err error
			total, err = r.client.count(gctx, partnershipIntensityContractsTable, scope, where)
			return err
		})
		if err := g.Wait(); err != nil {
			return nil, 0, err
		}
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

// partnershipIntensityClauses converts the filter. Regions are not
// conditions: they travel in the scope.
func partnershipIntensityClauses(filter export.GetIndicatorFilter) []*analyticsv1.Clause {
	in, contains := analyticsv1.Operator_OPERATOR_IN, analyticsv1.Operator_OPERATOR_CONTAINS
	search := filter.SearchText

	var clauses []*analyticsv1.Clause
	if len(filter.Years) > 0 {
		clauses = append(clauses, anyOf(condition("year", in, integerValues(filter.Years)...)))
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
