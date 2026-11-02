package companyindicators

import (
	"log/slog"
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
		{name: "unspecified", indicatorType: new(companyindicatorsmodel.IndicatorUnspecified), expected: 100},
		{name: "super dumping", indicatorType: new(companyindicatorsmodel.IndicatorSuperDumping), expected: 11},
		{name: "minimal dumping", indicatorType: new(companyindicatorsmodel.IndicatorMinimalDumping), expected: 12},
		{name: "contract sum increase", indicatorType: new(companyindicatorsmodel.IndicatorContractSumIncrease), expected: 13},
		{name: "contract fragmentation", indicatorType: new(companyindicatorsmodel.IndicatorContractFragmentation), expected: 14},
		{name: "partnership intensity", indicatorType: new(companyindicatorsmodel.IndicatorPartnershipIntensity), expected: 15},
		{name: "accelerated payments", indicatorType: new(companyindicatorsmodel.IndicatorAcceleratedPayments), expected: 16},
		{name: "joint bidders", indicatorType: new(companyindicatorsmodel.IndicatorJointBidders), expected: 17},
		{name: "anomalous prices", indicatorType: new(companyindicatorsmodel.IndicatorAnomalousPrices), expected: 18},
		{name: "seasonal year end spike", indicatorType: new(companyindicatorsmodel.IndicatorSeasonalYearEndSpike), expected: 19},
		{name: "duplicate plan costs", indicatorType: new(companyindicatorsmodel.IndicatorDuplicatePlanCosts), expected: 20},
		{name: "unit quantity anomalies", indicatorType: new(companyindicatorsmodel.IndicatorUnitQuantityAnomalies), expected: 21},
		{name: "all", indicatorType: new(companyindicatorsmodel.IndicatorAll), expected: 100},
		{name: "unknown", indicatorType: new(companyindicatorsmodel.IndicatorType("unknown")), expected: 100},
	}

	service := &Service{logger: slog.New(slog.DiscardHandler)}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.expected, service.calculateTotalCount(summary, tt.indicatorType))
		})
	}
}
