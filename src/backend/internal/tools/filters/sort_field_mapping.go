//nolint:cyclop // This file contains simple but numerous switch statements for field mappings
package filters

import (
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
)

// mapSortField maps frontend sort field names to actual database column names.
func mapSortField(field string, indicator pbshared.SortIndicator) string {
	//nolint:exhaustive // Only specific indicators need field mappings
	switch indicator {
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE:
		switch field {
		case "ID":
			return "cd.id"
		case "CONTRACT_SUM_DIFF_PERCENT":
			return "cd.contract_sum_diff_percent"
		case "FIRST_ID":
			return "cd.first_id"
		case "LAST_ID":
			return "cd.last_id"
		}
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION:
		switch field {
		case "ID":
			return "cf.id"
		case "COUNT":
			return "cf.contract_count"
		}
	case pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING:
		switch field {
		case "ID":
			return "dc.id"
		case "DUMPING_PERCENT":
			return "dc.dumping_percent"
		}
	case pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING:
		switch field {
		case "ID":
			return "mdc.id"
		case "DUMPING_PERCENT":
			return "mdc.dumping_percent"
		}
	case pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS:
		switch field {
		case "ID":
			return "pc.id"
		case "DAYS_DIFF":
			return "pc.days_diff"
		}
	case pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY:
		switch field {
		case "ID":
			return "csp.id"
		case "INTENSITY":
			return "csp.intensity"
		case "CONTRACT_COUNT":
			return "csp.contract_count"
		}
	case pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS:
		switch field {
		case "ID":
			return "jb.id"
		case "JOINT_PARTICIPATION_COUNT":
			return "jb.joint_participation_count"
		}
	}
	// Return field as-is if no mapping found (for backward compatibility with defaults)
	return field
}
