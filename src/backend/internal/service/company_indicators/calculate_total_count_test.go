package companyindicators

import (
	"testing"

	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/stretchr/testify/assert"
)

func TestCalculateTotalCount_AllIndicatorTypes(t *testing.T) {
	t.Parallel()

	summary := &companyindicatorsmodel.IndicatorSummary{
		TotalCount:                   100,
		DumpingContractsCount:        11,
		MinimalDumpingContractsCount: 12,
		ContractDiffCount:            13,
		ContractFragmentationCount:   14,
		CustomerSupplierPairCount:    15,
		ProblematicContractsCount:    16,
		FrequentCobiddersCount:       17,
		AnomalousPricesCount:         18,
		SeasonalYearEndSpikeCount:    19,
		DuplicatePlanCostsCount:      20,
		UnitQuantityAnomaliesCount:   21,
	}

	tests := []struct {
		name          string
		indicatorType *pbshared.SortIndicator
		expected      int32
	}{
		{name: "nil", expected: 100},
		{name: "unspecified", indicatorType: sortIndicatorPtr(pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED), expected: 100},
		{name: "super dumping", indicatorType: sortIndicatorPtr(pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING), expected: 11},
		{name: "minimal dumping", indicatorType: sortIndicatorPtr(pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING), expected: 12},
		{name: "contract sum increase", indicatorType: sortIndicatorPtr(pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE), expected: 13},
		{name: "contract fragmentation", indicatorType: sortIndicatorPtr(pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION), expected: 14},
		{name: "partnership intensity", indicatorType: sortIndicatorPtr(pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY), expected: 15},
		{name: "accelerated payments", indicatorType: sortIndicatorPtr(pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS), expected: 16},
		{name: "joint bidders", indicatorType: sortIndicatorPtr(pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS), expected: 17},
		{name: "anomalous prices", indicatorType: sortIndicatorPtr(pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES), expected: 18},
		{name: "seasonal year end spike", indicatorType: sortIndicatorPtr(pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE), expected: 19},
		{name: "duplicate plan costs", indicatorType: sortIndicatorPtr(pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS), expected: 20},
		{name: "unit quantity anomalies", indicatorType: sortIndicatorPtr(pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES), expected: 21},
		{name: "all", indicatorType: sortIndicatorPtr(pbshared.SortIndicator_SORT_INDICATOR_ALL), expected: 100},
		{name: "unknown", indicatorType: sortIndicatorPtr(pbshared.SortIndicator(999)), expected: 100},
	}

	service := &Service{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.expected, service.calculateTotalCount(summary, tt.indicatorType))
		})
	}
}

func sortIndicatorPtr(indicator pbshared.SortIndicator) *pbshared.SortIndicator {
	return &indicator
}
