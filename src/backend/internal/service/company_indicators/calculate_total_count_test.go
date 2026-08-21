package companyindicators

import (
	"testing"

	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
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
		indicatorType *companyindicatorsmodel.IndicatorType
		expected      int32
	}{
		{name: "nil", expected: 100},
		{name: "unspecified", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorUnspecified), expected: 100},
		{name: "super dumping", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorSuperDumping), expected: 11},
		{name: "minimal dumping", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorMinimalDumping), expected: 12},
		{name: "contract sum increase", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorContractSumIncrease), expected: 13},
		{name: "contract fragmentation", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorContractFragmentation), expected: 14},
		{name: "partnership intensity", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorPartnershipIntensity), expected: 15},
		{name: "accelerated payments", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorAcceleratedPayments), expected: 16},
		{name: "joint bidders", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorJointBidders), expected: 17},
		{name: "anomalous prices", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorAnomalousPrices), expected: 18},
		{name: "seasonal year end spike", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorSeasonalYearEndSpike), expected: 19},
		{name: "duplicate plan costs", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorDuplicatePlanCosts), expected: 20},
		{name: "unit quantity anomalies", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorUnitQuantityAnomalies), expected: 21},
		{name: "all", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorAll), expected: 100},
		{name: "unknown", indicatorType: sortIndicatorPtr(companyindicatorsmodel.IndicatorType("unknown")), expected: 100},
	}

	service := &Service{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.expected, service.calculateTotalCount(summary, tt.indicatorType))
		})
	}
}

func sortIndicatorPtr(indicator companyindicatorsmodel.IndicatorType) *companyindicatorsmodel.IndicatorType {
	return &indicator
}
