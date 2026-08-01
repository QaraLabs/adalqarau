package filters

import (
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

// mapSortField maps frontend sort field names to actual database column names.
func mapSortField(field string, indicator pbshared.SortIndicator) (string, bool) {
	if indicatorFields, ok := sortFieldMappings()[indicator]; ok {
		if mappedField, exists := indicatorFields[field]; exists {
			return mappedField, true
		}
	}
	for _, criterion := range SelectDefaultSortCriteria(indicator) {
		if criterion.SortField == field {
			return field, true
		}
	}

	return "", false
}

func IsAllowedClientSortField(field string, indicator pbshared.SortIndicator) bool {
	_, ok := sortFieldMappings()[indicator][field]
	return ok
}

func sortFieldMappings() map[pbshared.SortIndicator]map[string]string {
	return map[pbshared.SortIndicator]map[string]string{
		pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED: {},
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE: {
			"ID":                        "cd.id",
			"CONTRACT_SUM_DIFF_PERCENT": "cd.contract_sum_diff_percent",
			"FIRST_ID":                  "cd.first_id",
			"LAST_ID":                   "cd.last_id",
		},
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION: {
			"ID":    "cf.id",
			"COUNT": "cf.contract_count",
		},
		pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING: {
			"ID":              "dc.id",
			"DUMPING_PERCENT": "dc.dumping_percent",
		},
		pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING: {
			"ID":              "mdc.id",
			"DUMPING_PERCENT": "mdc.dumping_percent",
		},
		pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS: {
			"ID":        "pc.id",
			"DAYS_DIFF": "pc.days_diff",
		},
		pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY: {
			"ID":             "csp.id",
			"INTENSITY":      "csp.intensity",
			"CONTRACT_COUNT": "csp.contract_count",
		},
		pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS: {
			"ID":                        "jb.id",
			"JOINT_PARTICIPATION_COUNT": "jb.joint_participation_count",
		},
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES: {},
		pbshared.SortIndicator_SORT_INDICATOR_ALL:              {},
	}
}
