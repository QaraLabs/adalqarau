package analytics

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
)

const (
	anomalousPricesTable = "anomalous_prices"

	// The API's deviation type of low prices, which are never anomalies. The
	// other types match every anomaly.
	anomalousPricesUnderpriced = 2
)

// AnomalousPricesReads serves the anomalous prices indicator's reads from the
// published analytics build.
type AnomalousPricesReads struct {
	client *Client
}

// AnomalousPricesReads returns the indicator's read adapter.
func (c *Client) AnomalousPricesReads() *AnomalousPricesReads {
	return &AnomalousPricesReads{client: c}
}

// anomalousPricesSortable maps the API's sort fields to table columns. The
// deviation is the one from the group's median, which every anomaly has. The
// deviation from the reference price is signed: the lowest prices against it
// come last in descending order.
var anomalousPricesSortable = map[string]string{
	"DEVIATION_PERCENTAGE":          "goszakup_deviation_pct",
	"ENSTRU_DEVIATION_PERCENTAGE":   "enstru_deviation_pct",
	"GOSZAKUP_DEVIATION_PERCENTAGE": "goszakup_deviation_pct",
	"ACTUAL_PRICE":                  "actual_price",
	"ENSTRU_MEDIAN_PRICE":           "enstru_median_price",
	"GOSZAKUP_MEDIAN_PRICE":         "goszakup_median_price",
	"ID":                            "id",
}

// List returns one page of anomalies, the largest deviation first unless the
// filter sorts otherwise, with the number of anomalies matching the filter.
func (r *AnomalousPricesReads) List(
	ctx context.Context,
	params export.AnomalousPriceCriteria,
) ([]export.AnomalousPrice, int64, error) {
	where, matches := anomalousPricesClauses(params)
	if !matches {
		return []export.AnomalousPrice{}, 0, nil
	}
	page := max(params.Page, 1)
	// The largest page of the API is also the largest page of the analytics service.
	limit := min(max(params.Limit, 1), export.MaxLimit, maxPageSize)

	found, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table:     anomalousPricesTable,
		Scope:     anomalousPricesScope(params.Regions),
		Where:     where,
		OrderBy:   []*analyticsv1.Order{anomalousPricesOrder(params)},
		Page:      &analyticsv1.Page{Limit: uint32(limit), Offset: uint64(page-1) * uint64(limit)},
		WithTotal: true,
	})
	if err != nil {
		return nil, 0, err
	}
	return anomalousPricesOf(found.records), int64(found.total), nil
}

// ListForExport returns the Limit anomalies from Offset on, in the order of
// List. Unlike a page of the API it is not capped at one analytics page, so an
// export sees exactly the rows it asked for.
func (r *AnomalousPricesReads) ListForExport(
	ctx context.Context,
	params export.AnomalousPriceCriteria,
) ([]export.AnomalousPrice, error) {
	where, matches := anomalousPricesClauses(params)
	if !matches {
		return []export.AnomalousPrice{}, nil
	}
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   anomalousPricesTable,
		Scope:   anomalousPricesScope(params.Regions),
		Where:   where,
		OrderBy: []*analyticsv1.Order{anomalousPricesOrder(params)},
		Page:    &analyticsv1.Page{Limit: uint32(max(params.Limit, 0)), Offset: uint64(max(params.Offset, 0))},
	})
	if err != nil {
		return nil, err
	}
	return anomalousPricesOf(rows), nil
}

// StreamForExport reads every anomaly the criteria match, in the order of
// List, in one pass, and hands them on in batches of up to size. Offset and
// Limit do not apply.
func (r *AnomalousPricesReads) StreamForExport(
	ctx context.Context,
	params export.AnomalousPriceCriteria,
	size int,
	yield func([]export.AnomalousPrice) error,
) error {
	where, matches := anomalousPricesClauses(params)
	if !matches {
		return nil
	}
	return r.client.exportBatches(ctx, &analyticsv1.ExportRequest{
		Table:   anomalousPricesTable,
		Scope:   anomalousPricesScope(params.Regions),
		Where:   where,
		OrderBy: []*analyticsv1.Order{anomalousPricesOrder(params)},
	}, size, func(rows []record) error {
		return yield(anomalousPricesOf(rows))
	})
}

// ListExportBatch returns up to limit anomalies with an identifier greater
// than afterID, in identifier order. The filter's page and sort do not apply.
func (r *AnomalousPricesReads) ListExportBatch(
	ctx context.Context,
	params export.AnomalousPriceCriteria,
	afterID int64,
	limit int32,
) ([]export.AnomalousPrice, error) {
	where, matches := anomalousPricesClauses(params)
	if !matches {
		return []export.AnomalousPrice{}, nil
	}
	where = append(where,
		anyOf(condition("id", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{afterID})...)))
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: anomalousPricesTable,
		Scope: anomalousPricesScope(params.Regions),
		Where: where,
		// The table is stored by contract and planned item, so the cursor's
		// order has to be asked for.
		OrderBy: []*analyticsv1.Order{order("id", false)},
		Page:    &analyticsv1.Page{Limit: uint32(max(limit, 0))},
	})
	if err != nil {
		return nil, err
	}
	return anomalousPricesOf(rows), nil
}

// Comparison returns an anomaly with the group and the boundary that made it
// one, and the purchase that stands for the group's median. An anomaly outside
// the caller's regions is not found: indicator.ErrRiskIndicatorNotFound.
//
// Groups span the whole country. Their numbers are shown to every caller, but
// the median purchase is a record of its own and is left out when its contract
// is outside the caller's regions.
func (r *AnomalousPricesReads) Comparison(ctx context.Context, id int64) (anomalousprices.PriceComparison, error) {
	scope, err := callerScope(ctx)
	if err != nil {
		return anomalousprices.PriceComparison{}, err
	}
	client := r.client
	if !scope.GetAllRegions() {
		if client, err = client.consistent(ctx); err != nil {
			return anomalousprices.PriceComparison{}, err
		}
	}
	found, err := client.query(ctx, &analyticsv1.QueryRequest{
		Table: anomalousPricesTable,
		Scope: scope,
		Where: []*analyticsv1.Clause{
			anyOf(condition("id", analyticsv1.Operator_OPERATOR_IN, integerValues([]int64{id})...)),
		},
		Page: &analyticsv1.Page{Limit: 1},
	})
	if err != nil {
		return anomalousprices.PriceComparison{}, err
	}
	if len(found.records) == 0 {
		return anomalousprices.PriceComparison{}, fmt.Errorf("analytics: anomalous price %d: %w", id, indicator.ErrRiskIndicatorNotFound)
	}
	comparison := anomalousPricesComparison(found.records[0])
	if comparison.Median != nil && !scope.GetAllRegions() {
		visible, visibleErr := client.contractSuppliers(ctx, scope, []int64{comparison.Median.ContractID})
		if visibleErr != nil {
			return anomalousprices.PriceComparison{}, visibleErr
		}
		if _, ok := visible[comparison.Median.ContractID]; !ok {
			comparison.Median = nil
		}
	}
	return comparison, nil
}

// AvailableYears returns the financial years that have an anomaly, newest
// first.
func (r *AnomalousPricesReads) AvailableYears(ctx context.Context) ([]int32, error) {
	return r.client.availableYears(ctx, anomalousPricesTable)
}

// ListAnomalousPricesYears returns the financial years that have an anomaly,
// newest first. The declared tables hold anomalies, not every contract, so
// years in which contracts exist but no anomaly was found are not returned.
func (r *AnomalousPricesReads) ListAnomalousPricesYears(ctx context.Context) ([]int, error) {
	available, err := r.AvailableYears(ctx)
	if err != nil {
		return nil, err
	}
	years := make([]int, 0, len(available))
	for _, year := range available {
		years = append(years, int(year))
	}
	return years, nil
}

// LastUpdatedAt returns when the build serving the indicator was published,
// or nil when nothing has been published yet.
func (r *AnomalousPricesReads) LastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return r.client.publishedAt(ctx)
}

// anomalousPricesScope converts the regions of a filter to a scope. The API
// has already reduced them to what the authenticated user may read; an empty
// list means the user may read every region.
func anomalousPricesScope(regionIDs []int) *analyticsv1.Scope {
	regions := make(region.Regions, 0, len(regionIDs))
	for _, regionID := range regionIDs {
		regions = append(regions, region.FromInt32(int32(regionID)))
	}
	return scopeOf(regions)
}

// anomalousPricesOrder returns the sort of a list: the filter's field when
// the table can sort by it, otherwise the deviation; descending unless the
// filter asks for ascending. The analytics service appends the table key, so pages are stable.
func anomalousPricesOrder(params export.AnomalousPriceCriteria) *analyticsv1.Order {
	column := anomalousPricesSortable["DEVIATION_PERCENTAGE"]
	if params.SortField != nil {
		if sortable, ok := anomalousPricesSortable[*params.SortField]; ok {
			column = sortable
		}
	}
	ascending := params.SortOrder != nil && *params.SortOrder == "ASC"
	return order(column, !ascending)
}

// anomalousPricesClauses converts the filter. Regions are not conditions:
// they travel in the scope. The second result is false when the filter can
// match no anomaly, so nothing has to be asked.
func anomalousPricesClauses(params export.AnomalousPriceCriteria) ([]*analyticsv1.Clause, bool) {
	in, contains, startsWith := analyticsv1.Operator_OPERATOR_IN, analyticsv1.Operator_OPERATOR_CONTAINS, analyticsv1.Operator_OPERATOR_STARTS_WITH
	var clauses []*analyticsv1.Clause

	years := params.Years
	if len(years) == 0 && params.Year != nil {
		years = []int32{int32(*params.Year)}
	}
	if len(years) > 0 {
		clauses = append(clauses, anyOf(condition("year", in, integerValues(years)...)))
	}
	if len(params.Months) > 0 {
		clauses = append(clauses,
			anyOf(condition("contract_date", analyticsv1.Operator_OPERATOR_MONTH_IN, integerValues(params.Months)...)))
	}
	if len(params.TradeMethods) > 0 {
		clauses = append(clauses, anyOf(condition("fakt_trade_name", in, textValues(params.TradeMethods...)...)))
	}

	if params.DeviationType != nil && *params.DeviationType == anomalousPricesUnderpriced {
		return nil, false
	}

	if search := strings.TrimSpace(params.CustomerSearch); search != "" {
		clauses = append(clauses, anyOf(
			condition("customer_bin", contains, textValues(search)...),
			condition("customer_name", contains, textValues(search)...),
		))
	}
	if search := strings.TrimSpace(params.CustomerBIN); search != "" {
		clauses = append(clauses, anyOf(condition("customer_bin", contains, textValues(search)...)))
	}
	if search := strings.TrimSpace(params.SupplierSearch); search != "" {
		clauses = append(clauses, anyOf(
			condition("supplier_bin", contains, textValues(search)...),
			condition("supplier_name", contains, textValues(search)...),
		))
	}
	if search := strings.TrimSpace(params.SupplierBIN); search != "" {
		clauses = append(clauses, anyOf(condition("supplier_bin", contains, textValues(search)...)))
	}

	if search := strings.TrimSpace(params.IDSearch); search != "" {
		// An anomaly is found by its whole identifier; text that is not a
		// number is no identifier.
		id, err := strconv.ParseInt(search, 10, 64)
		if err != nil {
			return nil, false
		}
		clauses = append(clauses, anyOf(condition("id", in, integerValues([]int64{id})...)))
	}
	if search := strings.TrimSpace(params.ContractID); search != "" {
		// The analytics service matches a number by the start of its decimal text only.
		clauses = append(clauses, anyOf(condition("contract_id", startsWith, textValues(search)...)))
	}
	if params.TruCode != nil && *params.TruCode != "" {
		clauses = append(clauses, anyOf(condition("ref_enstru_code", startsWith, textValues(*params.TruCode)...)))
	}

	if params.MinDeviation != nil {
		clauses = append(clauses, anyOf(condition("goszakup_deviation_pct",
			analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, numberValues(*params.MinDeviation)...)))
	}
	if params.MaxDeviation != nil {
		clauses = append(clauses, anyOf(condition("goszakup_deviation_pct",
			analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL, numberValues(*params.MaxDeviation)...)))
	}
	return clauses, true
}

func anomalousPricesOf(rows []record) []export.AnomalousPrice {
	prices := make([]export.AnomalousPrice, 0, len(rows))
	for _, row := range rows {
		prices = append(prices, anomalousPrice(row))
	}
	return prices
}

// anomalousPrice maps one row. Customer and Supplier stay nil: the service
// fills them from the company registry.
func anomalousPrice(row record) export.AnomalousPrice {
	return export.AnomalousPrice{
		ID:                    row.integer("id"),
		ContractID:            row.integer("contract_id"),
		ContractPlanID:        row.integer("contract_plan_id"),
		RefEnstruCode:         row.text("ref_enstru_code"),
		RefEnstruName:         anomalousPricesText(row, "ref_enstru_name"),
		RefUnitsCode:          row.text("ref_units_code"),
		ActualPrice:           row.number("actual_price"),
		ComparedPrice:         anomalousPricesNumber(row, "compared_price"),
		ComparedUnitCode:      row.text("compared_unit_code"),
		ComparedTo:            anomalousPricesText(row, "compared_to"),
		EnstruMedianPrice:     anomalousPricesNumber(row, "enstru_median_price"),
		EnstruDeviationPct:    anomalousPricesNumber(row, "enstru_deviation_pct"),
		GoszakupMedianPrice:   anomalousPricesNumber(row, "goszakup_median_price"),
		GoszakupDeviationPct:  anomalousPricesNumber(row, "goszakup_deviation_pct"),
		GoszakupLowerQuartile: anomalousPricesNumber(row, "goszakup_lower_quartile"),
		GoszakupUpperQuartile: anomalousPricesNumber(row, "goszakup_upper_quartile"),
		GoszakupBoundaryPrice: anomalousPricesNumber(row, "goszakup_boundary_price"),
		GoszakupGroupSize:     anomalousPricesInteger(row, "goszakup_group_size"),
		CustomerBin:           row.text("customer_bin"),
		SupplierBin:           row.text("supplier_bin"),
		RegionID:              int(row.integer("region_id")),
		Year:                  int(row.integer("year")),
	}
}

// anomalousPricesComparison maps one row to the comparison of its anomaly.
// The comparable purchase shares the anomaly's catalogue code, compared unit,
// and year, which is how it was chosen.
func anomalousPricesComparison(row record) anomalousprices.PriceComparison {
	comparedTo := anomalousPricesText(row, "compared_to")
	comparedUnitCode := anomalousPricesText(row, "compared_unit_code")
	year := int(row.integer("year"))

	comparison := anomalousprices.PriceComparison{
		Actual: anomalousprices.PriceContract{
			ContractID:       row.integer("contract_id"),
			ContractPlanID:   row.integer("contract_plan_id"),
			CustomerBin:      row.text("customer_bin"),
			SupplierBin:      row.text("supplier_bin"),
			RefEnstruCode:    row.text("ref_enstru_code"),
			RefUnitsCode:     row.text("ref_units_code"),
			RefEnstruName:    anomalousPricesText(row, "ref_enstru_name"),
			Price:            row.number("actual_price"),
			ComparedPrice:    new(row.number("compared_price")),
			ComparedTo:       comparedTo,
			ComparedUnitCode: comparedUnitCode,
			Year:             year,
			SignedVersion:    row.flag("signed_version"),
		},
		MedianPrice:         row.number("goszakup_median_price"),
		DeviationPercentage: row.number("goszakup_deviation_pct"),
		LowerQuartile:       anomalousPricesNumber(row, "goszakup_lower_quartile"),
		UpperQuartile:       anomalousPricesNumber(row, "goszakup_upper_quartile"),
		BoundaryPrice:       anomalousPricesNumber(row, "goszakup_boundary_price"),
		GroupSize:           anomalousPricesInteger(row, "goszakup_group_size"),
		ComparedTo:          comparedTo,
	}

	if row.integer("median_contract_id") > 0 && row.integer("median_contract_plan_id") > 0 {
		unitsCode := row.text("compared_unit_code")
		if unitsCode == "" {
			unitsCode = row.text("ref_units_code")
		}
		price := row.number("median_contract_price")
		comparison.Median = &anomalousprices.PriceContract{
			ContractID:       row.integer("median_contract_id"),
			ContractPlanID:   row.integer("median_contract_plan_id"),
			CustomerBin:      row.text("median_customer_bin"),
			SupplierBin:      row.text("median_supplier_bin"),
			RefEnstruCode:    row.text("ref_enstru_code"),
			RefUnitsCode:     unitsCode,
			RefEnstruName:    anomalousPricesText(row, "median_ref_enstru_name"),
			Price:            price,
			ComparedPrice:    &price,
			ComparedUnitCode: &unitsCode,
			Year:             year,
			SignedVersion:    row.flag("median_signed_version"),
		}
	}
	return comparison
}

// anomalousPricesText returns a text column, or nil when it is missing or
// empty.
func anomalousPricesText(row record, column string) *string {
	value := row.text(column)
	if value == "" {
		return nil
	}
	return &value
}

// anomalousPricesNumber returns a number column, or nil when the row has no
// value for it.
func anomalousPricesNumber(row record, column string) *float64 {
	if !row.has(column) {
		return nil
	}
	return new(row.number(column))
}

// anomalousPricesInteger returns an integer column, or nil when the row has no
// value for it.
func anomalousPricesInteger(row record, column string) *int64 {
	if !row.has(column) {
		return nil
	}
	return new(row.integer(column))
}
