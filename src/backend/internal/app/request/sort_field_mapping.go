package request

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
	roadmapFields := map[string]string{
		"ID": "ID", "YEAR": "YEAR", "REGION": "REGION", "AMOUNT": "AMOUNT", "SHARE": "SHARE", "COUNT": "COUNT",
	}
	return map[pbshared.SortIndicator]map[string]string{
		pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED: {},
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE: {
			"ID":                        "cd.id",
			"CONTRACT_SUM_DIFF_PERCENT": "cd.contract_sum_diff_percent",
			"FIRST_ID":                  "cd.first_id",
			"LAST_ID":                   "cd.last_id",
			"YEAR":                      "cd.year",
			"REGION":                    "cd.region_id",
		},
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION: {
			"ID": "cf.id", "COUNT": "cf.contract_count", "YEAR": "cf.year", "REGION": "cf.region_id",
		},
		pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING: {
			"ID": "dc.id", "DUMPING_PERCENTAGE": "dc.dumping_percentage",
			"TOTAL_PLANNED_SUM": "dc.total_planned_sum", "TOTAL_CONTRACT_SUM": "dc.total_contract_sum",
			"YEAR": "dc.year", "REGION": "dc.region_id",
		},
		pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING: {
			"ID": "mdc.id", "DUMPING_PERCENTAGE": "mdc.dumping_percentage",
			"TOTAL_PLANNED_SUM": "mdc.total_planned_sum", "TOTAL_CONTRACT_SUM": "mdc.total_contract_sum",
			"YEAR": "mdc.year", "REGION": "mdc.region_id",
		},
		pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS: {
			"ID": "pc.id", "CONTRACT_NUMBER_SYS": "pc.contract_number_sys", "CRDATE": "pc.crdate",
			"PAY_DATE": "pc.pay_date", "PAY_SUM": "pc.pay_sum",
			"YEAR": "pc.year", "REGION": "pc.region_id",
		},
		pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY: {
			"ID": "csp.id", "CUSTOMER_PERCENTAGE": "csp.customer_percentage",
			"SUPPLIER_PERCENTAGE": "csp.supplier_percentage", "COUNT": "csp.count",
			"YEAR": "csp.year", "REGION": "csp.region_id",
		},
		pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS: {
			"ID": "jb.id", "JOINT_TENDER_COUNT": "jb.joint_tender_count",
			"PARTICIPANT_1_PERCENTAGE": "jb.participant_1_percentage",
			"PARTICIPANT_2_PERCENTAGE": "jb.participant_2_percentage",
			"YEAR":                     "jb.year", "REGION": "jb.region_id",
		},
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES: {
			"DEVIATION_PERCENTAGE":          "DEVIATION_PERCENTAGE",
			"ENSTRU_DEVIATION_PERCENTAGE":   "ENSTRU_DEVIATION_PERCENTAGE",
			"GOSZAKUP_DEVIATION_PERCENTAGE": "GOSZAKUP_DEVIATION_PERCENTAGE",
			"ACTUAL_PRICE":                  "ACTUAL_PRICE",
			"ENSTRU_MEDIAN_PRICE":           "ENSTRU_MEDIAN_PRICE",
			"GOSZAKUP_MEDIAN_PRICE":         "GOSZAKUP_MEDIAN_PRICE",
			"ID":                            "ID",
			"YEAR":                          "YEAR",
			"REGION":                        "REGION",
		},
		pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE: {
			"ID": "ID", "SPIKE_MONTH": "SPIKE_MONTH", "SPIKE_MONTH_SUM": "SPIKE_MONTH_SUM",
			"AVERAGE_MONTH_SUM": "AVERAGE_MONTH_SUM", "SPIKE_RATIO": "SPIKE_RATIO", "CONTRACT_COUNT": "CONTRACT_COUNT",
			"YEAR": "YEAR", "REGION": "REGION",
		},
		pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS: {
			"ID": "ID", "REF_ENSTRU_CODE": "REF_ENSTRU_CODE", "DUPLICATE_PRICE": "DUPLICATE_PRICE",
			"DUPLICATE_COUNT": "DUPLICATE_COUNT", "DUPLICATE_SUM": "DUPLICATE_SUM",
			"YEAR": "YEAR", "REGION": "REGION",
		},
		pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES: {
			"ID": "ID", "REF_ENSTRU_CODE": "REF_ENSTRU_CODE", "QUANTITY": "QUANTITY", "UNIT_PRICE": "UNIT_PRICE",
			"GROUP_AVG_UNIT_PRICE": "GROUP_AVG_UNIT_PRICE", "ZSCORE": "ZSCORE", "GROUP_SIZE": "GROUP_SIZE",
			"YEAR": "YEAR", "REGION": "REGION",
		},
		pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION:   roadmapFields,
		pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED:                roadmapFields,
		pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION: roadmapFields,
		pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT:          roadmapFields,
		pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS:     roadmapFields,
		pbshared.SortIndicator_SORT_INDICATOR_SUSPICIOUS_CONTRACTS: {
			"score": "score", "lastUpdateDate": "lastUpdateDate", "contractSum": "contractSum",
		},
		pbshared.SortIndicator_SORT_INDICATOR_ALL: {},
	}
}
