package service

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

func (s *Service) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.CustomerSupplierPair, error) {
	params := buildPartnershipIntensityParams(filter)
	rows, err := s.queries.ListPartnershipIntensitiesExportBatch(
		ctx,
		db.ListPartnershipIntensitiesExportBatchParams{
			AfterID: afterID, Status: params.Status, IncludeHidden: params.IncludeHidden,
			RegionIds: params.RegionIds, Year: params.Year, CustomerSearch: params.CustomerSearch,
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
			Status:             common.IndicatorStatus(row.Status), Reason: row.Reason,
			AssignedTo: row.AssignedTo, AssignedToName: row.AssignedToName,
			Hidden: row.Hidden, Year: row.Year,
		})
	}
	return pairs, nil
}

func (s *Service) GetCustomerSupplierPairs(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.CustomerSupplierPair, int, error) {
	const op = "service.Service.GetCustomerSupplierPairs"

	cacheKey := cache.GenerateKey("partnership_intensity:get", filter)
	var cached struct {
		Pairs []analysis.CustomerSupplierPair
		Count int
	}
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached.Pairs, cached.Count, nil
	}

	queryParams := buildPartnershipIntensityParams(filter)
	totalCount, err := s.queries.CountPartnershipIntensities(
		ctx,
		buildCountPartnershipIntensityParams(queryParams),
	)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: count partnership intensities: %w", op, err)
	}

	var customerSupplierPairs []analysis.CustomerSupplierPair
	if filter.IsFetchAll {
		rows, listErr := s.queries.ListPartnershipIntensitiesAll(
			ctx,
			db.ListPartnershipIntensitiesAllParams{
				Status:         queryParams.Status,
				IncludeHidden:  queryParams.IncludeHidden,
				RegionIds:      queryParams.RegionIds,
				Year:           queryParams.Year,
				CustomerSearch: queryParams.CustomerSearch,
				SupplierSearch: queryParams.SupplierSearch,
				IDSearchID:     queryParams.IDSearchID,
				IDSearchText:   queryParams.IDSearchText,
				SortField:      queryParams.SortField,
				SortAsc:        queryParams.SortAsc,
			},
		)
		if listErr != nil {
			return nil, 0, fmt.Errorf("%s: list partnership intensities: %w", op, listErr)
		}
		customerSupplierPairs = mapPartnershipIntensityAllRows(rows)
	} else {
		rows, listErr := s.queries.ListPartnershipIntensities(ctx, queryParams)
		if listErr != nil {
			return nil, 0, fmt.Errorf("%s: list partnership intensities: %w", op, listErr)
		}
		customerSupplierPairs = mapPartnershipIntensityRows(rows)
	}

	customerSupplierPairs, err = s.EnrichCustomerSupplierPairs(ctx, customerSupplierPairs)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	_ = s.cache.Set(ctx, cacheKey, struct {
		Pairs []analysis.CustomerSupplierPair
		Count int
	}{
		Pairs: customerSupplierPairs,
		Count: int(totalCount),
	})

	return customerSupplierPairs, int(totalCount), nil
}

func buildCountPartnershipIntensityParams(
	params db.ListPartnershipIntensitiesParams,
) db.CountPartnershipIntensitiesParams {
	return db.CountPartnershipIntensitiesParams{
		Status:         params.Status,
		IncludeHidden:  params.IncludeHidden,
		RegionIds:      params.RegionIds,
		Year:           params.Year,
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
		Status:         statusPtr(filter.Status),
		IncludeHidden:  filter.Hidden,
		RegionIds:      regionIDs(filter),
		Year:           filter.Year,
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
	if customer := strings.TrimSpace(searchText.Customer); customer != "" {
		search.customer = &customer
	}
	if supplier := strings.TrimSpace(searchText.Supplier); supplier != "" {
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
		return "missing_bins", true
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
	case strings.Contains(criterion, "status"):
		return "status", sortAsc
	case strings.Contains(criterion, "id"):
		return "id", sortAsc
	default:
		return "missing_bins", true
	}
}

func statusPtr(status int32) *int32 {
	if status == 0 {
		return nil
	}
	return &status
}

func regionIDs(filter export.GetIndicatorFilter) []int32 {
	if len(filter.Regions) == 0 {
		return nil
	}
	return filter.Regions.ToInt32s()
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
			Status:             common.IndicatorStatus(row.Status),
			Reason:             row.Reason,
			AssignedTo:         row.AssignedTo,
			AssignedToName:     row.AssignedToName,
			Hidden:             row.Hidden,
			Year:               row.Year,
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
			Status:             common.IndicatorStatus(row.Status),
			Reason:             row.Reason,
			AssignedTo:         row.AssignedTo,
			AssignedToName:     row.AssignedToName,
			Hidden:             row.Hidden,
			Year:               row.Year,
		})
	}
	return items
}

func (s *Service) EnrichCustomerSupplierPairs(
	ctx context.Context,
	pairs []analysis.CustomerSupplierPair,
) ([]analysis.CustomerSupplierPair, error) {
	const op = "service.Service.EnrichCustomerSupplierPairs"

	if len(pairs) == 0 || s.customerSupplierRepo == nil {
		return pairs, nil
	}

	bins := make(map[string]struct{})
	for _, pair := range pairs {
		if pair.SupplierBIN != "" {
			bins[pair.SupplierBIN] = struct{}{}
		}
		if pair.CustomerBIN != "" {
			bins[pair.CustomerBIN] = struct{}{}
		}
	}

	binList := make([]string, 0, len(bins))
	for bin := range bins {
		binList = append(binList, bin)
	}
	sort.Strings(binList)

	companies := make(map[string]*company.Company)
	if len(binList) > 0 {
		var err error
		companies, err = s.customerSupplierRepo.GetCompaniesByBINs(ctx, binList)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	for i, pair := range pairs {
		if supplier, exists := companies[pair.SupplierBIN]; exists {
			pairs[i].Supplier = *supplier
		} else if pair.SupplierBIN != "" {
			pairs[i].Supplier = company.Company{BIN: pair.SupplierBIN}
		}
		if customer, exists := companies[pair.CustomerBIN]; exists {
			pairs[i].Customer = *customer
		} else if pair.CustomerBIN != "" {
			pairs[i].Customer = company.Company{BIN: pair.CustomerBIN}
		}

		// Convert percentages from 0-1 range to 0-100 range
		pairs[i].CustomerPercentage *= 100
		pairs[i].SupplierPercentage *= 100
	}

	return pairs, nil
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "service.Service.GetLastUpdatedAt"

	analyticsUpdatedAt, err := s.queries.GetIndicatorAnalyticsLastUpdatedAt(
		ctx,
		"PARTNERSHIP_INTENSITY",
	)
	if err != nil {
		return nil, fmt.Errorf("%s: analytics last updated: %w", op, err)
	}
	if value := sqlcutil.TimestamptzPtr(analyticsUpdatedAt); value != nil {
		return value, nil
	}

	lastUpdatedAt, err := s.queries.GetPartnershipIntensityLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sqlcutil.TimestamptzPtr(lastUpdatedAt), nil
}
