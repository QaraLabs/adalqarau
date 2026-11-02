package request

import (
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

// IndicatorSortQueries renders the criteria that apply to the indicator, or its
// default order when none does. It rejects a field outside the allow-list.
func IndicatorSortQueries(
	criteria []export.SortCriteria,
	indicator pbshared.SortIndicator,
) ([]string, error) {
	return renderSortQueries(selectIndicatorSortCriteria(criteria, indicator))
}

func selectIndicatorSortCriteria(
	criteria []export.SortCriteria,
	indicator pbshared.SortIndicator,
) []export.SortCriteria {
	filtered := make([]export.SortCriteria, 0, len(criteria))
	for _, criterion := range criteria {
		if criterion.Indicator == export.SortIndicator(indicator) {
			filtered = append(filtered, criterion)
		}
	}
	if len(filtered) == 0 {
		return SelectDefaultSortCriteria(indicator)
	}
	return filtered
}

func renderSortQueries(criteria []export.SortCriteria) ([]string, error) {
	var queries []string
	for _, criterion := range criteria {
		field, ok := mapSortField(criterion.SortField, pbshared.SortIndicator(criterion.Indicator))
		if !ok {
			return nil, fmt.Errorf("sort field %q is not allowed", criterion.SortField)
		}
		order := "ASC NULLS LAST"
		if criterion.SortOrder == export.SortOrderDescending {
			order = "DESC NULLS LAST"
		}
		queries = append(queries, fmt.Sprintf("%s %s", field, order))
	}
	return queries, nil
}

// SelectDefaultSortCriteria returns default sort criteria for different indicators.
func SelectDefaultSortCriteria(indicator pbshared.SortIndicator) []export.SortCriteria {
	criterion := func(field string, order export.SortOrder, appliesTo export.SortIndicator) export.SortCriteria {
		return export.SortCriteria{SortField: field, SortOrder: order, Indicator: appliesTo}
	}
	criteriaByIndicator := map[pbshared.SortIndicator][]export.SortCriteria{
		pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED: {},
		pbshared.SortIndicator_SORT_INDICATOR_ALL:         {},
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE: {
			criterion("CASE WHEN cd.customer_bin IS NULL OR TRIM(cd.customer_bin) = '' OR cd.supplier_bin IS NULL OR TRIM(cd.supplier_bin) = '' THEN 1 ELSE 0 END", export.SortOrderAscending, export.SortIndicatorContractSumIncrease),
			criterion("cd.last_contract_sum", export.SortOrderDescending, export.SortIndicatorContractSumIncrease),
		},
		pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY: {
			criterion("CASE WHEN customer_bin IS NULL OR TRIM(customer_bin) = '' OR supplier_bin IS NULL OR TRIM(supplier_bin) = '' THEN 1 ELSE 0 END", export.SortOrderAscending, export.SortIndicatorPartnershipIntensity),
			criterion("customer_percentage", export.SortOrderDescending, export.SortIndicatorPartnershipIntensity),
		},
		pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS: {
			criterion("CASE WHEN pc.customer_bin IS NULL OR TRIM(pc.customer_bin) = '' OR pc.supplier_bin IS NULL OR TRIM(pc.supplier_bin) = '' THEN 1 ELSE 0 END", export.SortOrderAscending, export.SortIndicatorAcceleratedPayments),
			criterion("pc.pay_date", export.SortOrderDescending, export.SortIndicatorAcceleratedPayments),
		},
		pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING: {
			criterion("CASE WHEN dc.customer_bin IS NULL OR TRIM(dc.customer_bin) = '' OR dc.supplier_bin IS NULL OR TRIM(dc.supplier_bin) = '' THEN 1 ELSE 0 END", export.SortOrderAscending, export.SortIndicatorSuperDumping),
			criterion("dc.dumping_percentage", export.SortOrderDescending, export.SortIndicatorSuperDumping),
		},
		pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING: {
			criterion("CASE WHEN mdc.customer_bin IS NULL OR TRIM(mdc.customer_bin) = '' OR mdc.supplier_bin IS NULL OR TRIM(mdc.supplier_bin) = '' THEN 1 ELSE 0 END", export.SortOrderAscending, export.SortIndicatorMinimalDumping),
			criterion("mdc.dumping_percentage", export.SortOrderDescending, export.SortIndicatorMinimalDumping),
		},
		pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS: {
			criterion("max_percentage", export.SortOrderDescending, export.SortIndicatorJointBidders),
		},
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES: {
			criterion("DEVIATION_PERCENTAGE", export.SortOrderDescending, export.SortIndicatorAnomalousPrices),
		},
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION: {
			criterion("cf.has_invalid_bins", export.SortOrderAscending, export.SortIndicatorContractFragmentation),
			criterion("cf.total_sum", export.SortOrderDescending, export.SortIndicatorContractFragmentation),
		},
	}

	if criteria, ok := criteriaByIndicator[indicator]; ok {
		return criteria
	}
	return []export.SortCriteria{}
}
