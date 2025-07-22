package tools

import (
	"fmt"
	"math"

	"errors"

	"github.com/DACA-Project/daca-api/internal/models"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
)

func FloatValueOrDash(f *float64) string {
	if f != nil {
		return fmt.Sprintf("%.2f", *f)
	}
	return "-"
}

func StringValueOrDash(s *string) string {
	if s != nil && *s != "" {
		return *s
	}
	return "-"
}

func RepackGetIndicatorFilter(
	page int32,
	limit int32,
	sortCriteria []models.SortCriteria,
	searchText models.SortOption,
	regions []int32,
	year int32,
	indicator pb_shared.SortIndicator,
	faktTradeMethod string,
) (models.GetIndicatorFilter, error) {
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 20
	}

	offset := (page - 1) * limit

	if len(sortCriteria) == 0 {
		defaultSorts := SelectDefaultSortCriteria(indicator)
		if len(defaultSorts) > 0 {
			sortCriteria = defaultSorts
		}
	}

	var sortQueries []string
	for _, sort := range sortCriteria {
		order := "ASC NULLS LAST"
		if sort.SortOrder == pb_shared.SortOrder_SORT_ORDER_ASC {
			order = "ASC NULLS LAST"
		}
		if sort.SortOrder == pb_shared.SortOrder_SORT_ORDER_DESC {
			order = "DESC NULLS LAST"
		}

		sortQueries = append(sortQueries, fmt.Sprintf("%s %s", sort.SortField, order))
	}

	return models.GetIndicatorFilter{
		Page:            page,
		Limit:           limit,
		Offset:          offset,
		SortCriteria:    sortQueries,
		IsFetchAll:      false,
		SearchText:      searchText,
		Regions:         regions,
		Year:            year,
		FaktTradeMethod: faktTradeMethod,
	}, nil
}

func ExtractSortCriteria(criteria []*pb_shared.SortCriteria) ([]models.SortCriteria, error) {
	var extractedCriteria []models.SortCriteria

	for _, crit := range criteria {
		indicator := crit.GetIndicator()
		sortField := crit.GetSortField()

		if sortField == "" {
			return nil, errors.New("sort field cannot be empty")
		}

		extractedCriteria = append(extractedCriteria, models.SortCriteria{
			SortField: sortField,
			SortOrder: crit.GetSortOrder(),
			Indicator: indicator,
		})
	}

	return extractedCriteria, nil
}

func GetTotalPages(totalCount int, limit int32) int {
	return int(math.Ceil(float64(totalCount) / float64(limit)))
}

func SelectDefaultSortCriteria(indicator pb_shared.SortIndicator) []models.SortCriteria {
	switch indicator {
	case pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF:
		return []models.SortCriteria{
			{
				SortField: "CASE WHEN cd.customer_bin IS NULL OR TRIM(cd.customer_bin) = '' OR cd.supplier_bin IS NULL OR TRIM(cd.supplier_bin) = '' THEN 1 ELSE 0 END",
				SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
				Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
			},
			{
				SortField: "c_last.contract_sum",
				SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
				Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
			},
		}
	case pb_shared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR:
		return []models.SortCriteria{
			{
				SortField: "CASE WHEN customer_bin IS NULL OR TRIM(customer_bin) = '' OR supplier_bin IS NULL OR TRIM(supplier_bin) = '' THEN 1 ELSE 0 END",
				SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
				Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR,
			},
			{
				SortField: "customer_percentage",
				SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
				Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR,
			},
		}
	case pb_shared.SortIndicator_SORT_INDICATOR_PROBLEMATIC_CONTRACT:
		return []models.SortCriteria{
			{
				SortField: "CASE WHEN pc.customer_bin IS NULL OR TRIM(pc.customer_bin) = '' OR pc.supplier_bin IS NULL OR TRIM(pc.supplier_bin) = '' THEN 1 ELSE 0 END",
				SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
				Indicator: pb_shared.SortIndicator_SORT_INDICATOR_PROBLEMATIC_CONTRACT,
			},
			{
				SortField: "pc.pay_date",
				SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
				Indicator: pb_shared.SortIndicator_SORT_INDICATOR_PROBLEMATIC_CONTRACT,
			},
		}
	case pb_shared.SortIndicator_SORT_INDICATOR_DUMPING_CONTRACT:
		return []models.SortCriteria{
			{
				SortField: "CASE WHEN dc.customer_bin IS NULL OR TRIM(dc.customer_bin) = '' OR dc.supplier_bin IS NULL OR TRIM(dc.supplier_bin) = '' THEN 1 ELSE 0 END",
				SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
				Indicator: pb_shared.SortIndicator_SORT_INDICATOR_DUMPING_CONTRACT,
			},
			{
				SortField: "dc.dumping_percentage",
				SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
				Indicator: pb_shared.SortIndicator_SORT_INDICATOR_DUMPING_CONTRACT,
			},
		}
	case pb_shared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT:
		return []models.SortCriteria{
			{
				SortField: "CASE WHEN mdc.customer_bin IS NULL OR TRIM(mdc.customer_bin) = '' OR mdc.supplier_bin IS NULL OR TRIM(mdc.supplier_bin) = '' THEN 1 ELSE 0 END",
				SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
				Indicator: pb_shared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT,
			},
			{
				SortField: "mdc.dumping_percentage",
				SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
				Indicator: pb_shared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT,
			},
		}
	case pb_shared.SortIndicator_SORT_INDICATOR_UNSPECIFIED:
		return []models.SortCriteria{} // No default sort criteria for undefined indicator
	case pb_shared.SortIndicator_SORT_INDICATOR_ALL:
		return []models.SortCriteria{} // No default sort criteria for all indicators
	default:
		return []models.SortCriteria{}
	}
}
