package filters

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/model/region"
	"github.com/DACA-Project/daca-api/internal/tools/logger"

	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
)

// Pagination constants.
const (
	// DefaultLimit is the default number of items per page when none is specified.
	DefaultLimit = 20
	// MaxLimit is the maximum allowed items per page to protect database performance.
	MaxLimit = 1000
	// MinLimit is the minimum allowed items per page.
	MinLimit = 1
	// DefaultPage is the default page number when none is specified.
	DefaultPage = 1
)

// RepackGetIndicatorFilter repacks filter parameters into a GetIndicatorFilter model.
func RepackGetIndicatorFilter(
	ctx context.Context,
	page int32,
	limit int32,
	sortCriteria []export.SortCriteria,
	searchText export.SortOption,
	regions region.Regions,
	year int32,
	indicator pbshared.SortIndicator,
	faktTradeMethod string,
	status int32,
) (export.GetIndicatorFilter, error) {
	// Validate and sanitize page parameter
	if page < DefaultPage {
		page = DefaultPage
	}

	// Validate and sanitize limit parameter
	if limit < MinLimit {
		limit = DefaultLimit
	} else if limit > MaxLimit {
		limit = MaxLimit
	}

	offset := (page - 1) * limit

	// Filter sort criteria by indicator
	var filteredSortCriteria []export.SortCriteria
	logger.Debug(
		ctx,
		"Filtering sort criteria",
		"originalCount",
		len(sortCriteria),
		"indicator",
		indicator,
	)

	for _, criterion := range sortCriteria {
		logger.Debug(
			ctx,
			"Checking criterion",
			"field",
			criterion.SortField,
			"criterionIndicator",
			criterion.Indicator,
			"targetIndicator",
			indicator,
		)
		if criterion.Indicator == indicator {
			filteredSortCriteria = append(filteredSortCriteria, criterion)
			logger.Debug(ctx, "Added criterion to filtered list", "field", criterion.SortField)
		}
	}

	// If no relevant criteria found, use defaults
	if len(filteredSortCriteria) == 0 {
		logger.Debug(ctx, "No matching criteria found, using defaults")
		defaultSorts := SelectDefaultSortCriteria(indicator)
		if len(defaultSorts) > 0 {
			filteredSortCriteria = defaultSorts
			logger.Debug(ctx, "Applied default sorts", "count", len(defaultSorts))
		}
	}

	sortCriteria = filteredSortCriteria
	logger.Debug(ctx, "Final sort criteria", "count", len(sortCriteria))

	var sortQueries []string
	for _, sort := range sortCriteria {
		order := "ASC NULLS LAST"
		if sort.SortOrder == pbshared.SortOrder_SORT_ORDER_ASC {
			order = "ASC NULLS LAST"
		}
		if sort.SortOrder == pbshared.SortOrder_SORT_ORDER_DESC {
			order = "DESC NULLS LAST"
		}

		sortQueries = append(sortQueries, fmt.Sprintf("%s %s", sort.SortField, order))
	}

	return export.GetIndicatorFilter{
		Page:            page,
		Limit:           limit,
		Offset:          offset,
		SortCriteria:    sortQueries,
		IsFetchAll:      false,
		SearchText:      searchText,
		Regions:         regions,
		Year:            year,
		FaktTradeMethod: faktTradeMethod,
		Status:          status,
	}, nil
}

// SelectDefaultSortCriteria returns default sort criteria for different indicators.
func SelectDefaultSortCriteria(indicator pbshared.SortIndicator) []export.SortCriteria {
	switch indicator {
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF:
		return []export.SortCriteria{
			{
				SortField: "CASE WHEN cd.customer_bin IS NULL OR TRIM(cd.customer_bin) = '' OR cd.supplier_bin IS NULL OR TRIM(cd.supplier_bin) = '' THEN 1 ELSE 0 END",
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
			},
			{
				SortField: "c_last.contract_sum",
				SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
			},
		}
	case pbshared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR:
		return []export.SortCriteria{
			{
				SortField: "CASE WHEN customer_bin IS NULL OR TRIM(customer_bin) = '' OR supplier_bin IS NULL OR TRIM(supplier_bin) = '' THEN 1 ELSE 0 END",
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR,
			},
			{
				SortField: "customer_percentage",
				SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR,
			},
		}
	case pbshared.SortIndicator_SORT_INDICATOR_PROBLEMATIC_CONTRACT:
		return []export.SortCriteria{
			{
				SortField: "CASE WHEN pc.customer_bin IS NULL OR TRIM(pc.customer_bin) = '' OR pc.supplier_bin IS NULL OR TRIM(pc.supplier_bin) = '' THEN 1 ELSE 0 END",
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_PROBLEMATIC_CONTRACT,
			},
			{
				SortField: "pc.pay_date",
				SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_PROBLEMATIC_CONTRACT,
			},
		}
	case pbshared.SortIndicator_SORT_INDICATOR_DUMPING_CONTRACT:
		return []export.SortCriteria{
			{
				SortField: "CASE WHEN dc.customer_bin IS NULL OR TRIM(dc.customer_bin) = '' OR dc.supplier_bin IS NULL OR TRIM(dc.supplier_bin) = '' THEN 1 ELSE 0 END",
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_DUMPING_CONTRACT,
			},
			{
				SortField: "dc.dumping_percentage",
				SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_DUMPING_CONTRACT,
			},
		}
	case pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT:
		return []export.SortCriteria{
			{
				SortField: "CASE WHEN mdc.customer_bin IS NULL OR TRIM(mdc.customer_bin) = '' OR mdc.supplier_bin IS NULL OR TRIM(mdc.supplier_bin) = '' THEN 1 ELSE 0 END",
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT,
			},
			{
				SortField: "mdc.dumping_percentage",
				SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT,
			},
		}
	case pbshared.SortIndicator_SORT_INDICATOR_FREQUENT_COBIDDERS:
		return []export.SortCriteria{
			{
				SortField: "max_percentage",
				SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_FREQUENT_COBIDDERS,
			},
		}
	case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES:
		return []export.SortCriteria{
			{
				SortField: "ap.enstru_deviation_pct",
				SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			},
		}
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION:
		return []export.SortCriteria{
			{
				SortField: "CASE WHEN cf.customer_bin IS NULL OR TRIM(cf.customer_bin) = '' OR cf.supplier_bin IS NULL OR TRIM(cf.supplier_bin) = '' THEN 1 ELSE 0 END",
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
			},
			{
				SortField: "cf.total_sum",
				SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
			},
		}
	case pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
		pbshared.SortIndicator_SORT_INDICATOR_ALL:
		return []export.SortCriteria{}
	}
	return []export.SortCriteria{}
}
