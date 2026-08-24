package partnershipintensity

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

func (r *Repository) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.CustomerSupplierPair, error) {
	params := buildPartnershipIntensityParams(filter)
	rows, err := r.queries.ListPartnershipIntensitiesExportBatch(
		ctx,
		db.ListPartnershipIntensitiesExportBatchParams{
			AfterID: afterID, RegionIds: params.RegionIds, YearIds: params.YearIds, CustomerSearch: params.CustomerSearch,
			SupplierSearch: params.SupplierSearch, IDSearchID: params.IDSearchID,
			IDSearchText: params.IDSearchText, LimitCount: limit,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("list partnership intensities export batch: %w", err)
	}
	pairs := make([]analysis.CustomerSupplierPair, 0, len(rows))
	for _, row := range rows {
		pairs = append(pairs, analysis.CustomerSupplierPair{
			ID: row.ID, CustomerBIN: row.CustomerBin, SupplierBIN: row.SupplierBin,
			Count: int(row.Count), CustomerPercentage: row.CustomerPercentage * 100,
			SupplierPercentage: row.SupplierPercentage * 100,
			Year:               row.Year,
			RegionID:           row.RegionID,
		})
	}
	return pairs, nil
}

func (r *Repository) List(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.CustomerSupplierPair, int64, error) {
	params := buildPartnershipIntensityParams(filter)
	total, err := r.queries.CountPartnershipIntensities(ctx, buildCountPartnershipIntensityParams(params))
	if err != nil {
		return nil, 0, fmt.Errorf("count partnership intensities: %w", err)
	}
	if filter.IsFetchAll {
		rows, listErr := r.queries.ListPartnershipIntensitiesAll(ctx, db.ListPartnershipIntensitiesAllParams{RegionIds: params.RegionIds, YearIds: params.YearIds, CustomerSearch: params.CustomerSearch, SupplierSearch: params.SupplierSearch, IDSearchID: params.IDSearchID, IDSearchText: params.IDSearchText, SortField: params.SortField, SortAsc: params.SortAsc})
		if listErr != nil {
			return nil, 0, fmt.Errorf("list partnership intensities: %w", listErr)
		}
		return mapPartnershipIntensityAllRows(rows), total, nil
	}
	if isDefaultPartnershipList(params) {
		rows, listErr := r.queries.ListPartnershipIntensitiesDefault(
			ctx,
			db.ListPartnershipIntensitiesDefaultParams{
				YearID: params.YearIds[0], LimitCount: params.LimitCount,
				OffsetCount: params.OffsetCount,
			},
		)
		if listErr != nil {
			return nil, 0, fmt.Errorf("list default partnership intensities: %w", listErr)
		}
		mapped := make([]db.ListPartnershipIntensitiesRow, len(rows))
		for i := range rows {
			mapped[i] = db.ListPartnershipIntensitiesRow(rows[i])
		}
		return mapPartnershipIntensityRows(mapped), total, nil
	}
	rows, err := r.queries.ListPartnershipIntensities(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list partnership intensities: %w", err)
	}
	return mapPartnershipIntensityRows(rows), total, nil
}

func isDefaultPartnershipList(params db.ListPartnershipIntensitiesParams) bool {
	return len(params.YearIds) == 1 && len(params.RegionIds) == 0 &&
		params.CustomerSearch == nil && params.SupplierSearch == nil &&
		params.IDSearchID == nil && params.IDSearchText == nil &&
		params.SortField == "customer_percentage" && !params.SortAsc
}

func buildCountPartnershipIntensityParams(
	params db.ListPartnershipIntensitiesParams,
) db.CountPartnershipIntensitiesParams {
	return db.CountPartnershipIntensitiesParams{
		RegionIds:      params.RegionIds,
		YearIds:        params.YearIds,
		CustomerSearch: params.CustomerSearch,
		SupplierSearch: params.SupplierSearch,
		IDSearchID:     params.IDSearchID,
		IDSearchText:   params.IDSearchText,
	}
}

func buildPartnershipIntensityParams(
	filter export.GetIndicatorFilter,
) db.ListPartnershipIntensitiesParams {
	limit := filter.Limit
	if limit < 1 {
		limit = 20
	}

	sortField, sortAsc := normalizePartnershipIntensitySort(filter.SortCriteria)
	search := buildPartnershipIntensitySearch(filter.SearchText)

	return db.ListPartnershipIntensitiesParams{
		RegionIds:      filter.Regions.ToInt32s(),
		YearIds:        partnershipYears(filter),
		CustomerSearch: search.customer,
		SupplierSearch: search.supplier,
		IDSearchID:     search.id,
		IDSearchText:   search.idText,
		SortField:      sortField,
		SortAsc:        sortAsc,
		LimitCount:     limit,
		OffsetCount:    filter.Offset,
	}
}

type partnershipIntensitySearch struct {
	customer *string
	supplier *string
	id       *int64
	idText   *string
}

func buildPartnershipIntensitySearch(searchText export.SortOption) partnershipIntensitySearch {
	var search partnershipIntensitySearch
	if customer := firstNonEmpty(searchText.CustomerBIN, searchText.Customer); customer != "" {
		search.customer = &customer
	}
	if supplier := firstNonEmpty(searchText.SupplierBIN, searchText.Supplier); supplier != "" {
		search.supplier = &supplier
	}
	idSearch := strings.TrimSpace(searchText.ID)
	if idSearch == "" {
		return search
	}
	if id, err := strconv.ParseInt(idSearch, 10, 64); err == nil {
		search.id = &id
		return search
	}
	search.idText = &idSearch
	return search
}

func normalizePartnershipIntensitySort(criteria []string) (string, bool) {
	if len(criteria) == 0 {
		return "customer_percentage", false
	}
	criterion := strings.ToLower(criteria[0])
	sortAsc := strings.Contains(criterion, " asc")
	switch {
	case strings.Contains(criterion, "case when customer_bin"):
		return "missing_bins", sortAsc
	case strings.Contains(criterion, "supplier_percentage"):
		return "supplier_percentage", sortAsc
	case strings.Contains(criterion, "customer_percentage"):
		return "customer_percentage", sortAsc
	case strings.Contains(criterion, "contract_count"),
		strings.Contains(criterion, " count"),
		strings.Contains(criterion, "csp.count"):
		return "count", sortAsc
	case strings.Contains(criterion, "customer_bin"):
		return "customer_bin", sortAsc
	case strings.Contains(criterion, "supplier_bin"):
		return "supplier_bin", sortAsc
	case strings.Contains(criterion, "region_id"):
		return "region_id", sortAsc
	case strings.Contains(criterion, "year"):
		return "year", sortAsc
	case strings.Contains(criterion, "id"):
		return "id", sortAsc
	default:
		return "customer_percentage", false
	}
}

func partnershipYears(filter export.GetIndicatorFilter) []int32 {
	if len(filter.Years) > 0 {
		return filter.Years
	}
	if filter.Year > 0 {
		return []int32{filter.Year}
	}
	return []int32{}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}

func mapPartnershipIntensityRows(
	rows []db.ListPartnershipIntensitiesRow,
) []analysis.CustomerSupplierPair {
	pairs := make([]analysis.CustomerSupplierPair, 0, len(rows))
	for _, row := range rows {
		pairs = append(pairs, analysis.CustomerSupplierPair{
			ID:                 row.ID,
			CustomerBIN:        row.CustomerBin,
			SupplierBIN:        row.SupplierBin,
			Count:              int(row.Count),
			CustomerPercentage: row.CustomerPercentage,
			SupplierPercentage: row.SupplierPercentage,
			Year:               row.Year,
			RegionID:           row.RegionID,
		})
	}
	return pairs
}

func mapPartnershipIntensityAllRows(
	rows []db.ListPartnershipIntensitiesAllRow,
) []analysis.CustomerSupplierPair {
	items := make([]analysis.CustomerSupplierPair, 0, len(rows))
	for _, row := range rows {
		items = append(items, analysis.CustomerSupplierPair{
			ID:                 row.ID,
			CustomerBIN:        row.CustomerBin,
			SupplierBIN:        row.SupplierBin,
			Count:              int(row.Count),
			CustomerPercentage: row.CustomerPercentage,
			SupplierPercentage: row.SupplierPercentage,
			Year:               row.Year,
			RegionID:           row.RegionID,
		})
	}
	return items
}

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "service.Service.GetLastUpdatedAt"

	analyticsUpdatedAt, err := r.queries.GetIndicatorAnalyticsLastUpdatedAt(
		ctx,
		"PARTNERSHIP_INTENSITY",
	)
	if err != nil {
		return nil, fmt.Errorf("%s: analytics last updated: %w", op, err)
	}
	if value := sqlcutil.TimestamptzPtr(analyticsUpdatedAt); value != nil {
		return value, nil
	}

	lastUpdatedAt, err := r.queries.GetPartnershipIntensityLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sqlcutil.TimestamptzPtr(lastUpdatedAt), nil
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	years, err := r.queries.ListPartnershipIntensityYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("list partnership intensity years: %w", err)
	}

	return years, nil
}
