package companyindicators_test

import (
	"testing"

	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pbcompanyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/stretchr/testify/assert"
)

func TestIndicatorAppearance(t *testing.T) {
	t.Parallel()

	appearance := company_indicators.IndicatorAppearance{
		ID:               1,
		IndicatorType:    pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		Role:             pbcompanyindicators.CompanyRole_COMPANY_ROLE_SUPPLIER,
		CounterpartyBIN:  "123456789012",
		CounterpartyName: "Test Company",
		Year:             2024,
		Details:          nil,
		CreatedAt:        "2024-01-01",
	}

	assert.Equal(t, int64(1), appearance.ID)
	assert.Equal(t, pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING, appearance.IndicatorType)
	assert.Equal(t, pbcompanyindicators.CompanyRole_COMPANY_ROLE_SUPPLIER, appearance.Role)
	assert.Equal(t, "123456789012", appearance.CounterpartyBIN)
	assert.Equal(t, "Test Company", appearance.CounterpartyName)
	assert.Equal(t, int32(2024), appearance.Year)
	assert.Nil(t, appearance.Details)
	assert.Equal(t, "2024-01-01", appearance.CreatedAt)
}

func TestIndicatorAppearance_WithDetails(t *testing.T) {
	t.Parallel()

	dumpingDetails := company_indicators.DumpingContractAppearance{
		ID:                1,
		DumpingPercentage: 45.5,
		TotalPlannedSum:   1000000.0,
		TotalContractSum:  545000.0,
		FaktTradeMethod:   "Method1",
	}

	appearance := company_indicators.IndicatorAppearance{
		ID:            1,
		IndicatorType: pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		Details:       dumpingDetails,
	}

	assert.NotNil(t, appearance.Details)
	details, ok := appearance.Details.(company_indicators.DumpingContractAppearance)
	assert.True(t, ok)
	assert.Equal(t, 45.5, details.DumpingPercentage)
}

func TestDumpingContractAppearance(t *testing.T) {
	t.Parallel()

	appearance := company_indicators.DumpingContractAppearance{
		ID:                1,
		DumpingPercentage: 35.5,
		TotalPlannedSum:   2000000.0,
		TotalContractSum:  1290000.0,
		FaktTradeMethod:   "Direct Purchase",
		CounterpartyBIN:   "987654321098",
		CounterpartyName:  "Counterparty Inc",
		Year:              2023,
		CreatedAt:         "2023-06-15",
	}

	assert.Equal(t, int64(1), appearance.ID)
	assert.Equal(t, 35.5, appearance.DumpingPercentage)
	assert.Equal(t, 2000000.0, appearance.TotalPlannedSum)
	assert.Equal(t, 1290000.0, appearance.TotalContractSum)
	assert.Equal(t, "Direct Purchase", appearance.FaktTradeMethod)
	assert.Equal(t, "987654321098", appearance.CounterpartyBIN)
	assert.Equal(t, "Counterparty Inc", appearance.CounterpartyName)
	assert.Equal(t, int32(2023), appearance.Year)
	assert.Equal(t, "2023-06-15", appearance.CreatedAt)
}

func TestContractDiffAppearance(t *testing.T) {
	t.Parallel()

	appearance := company_indicators.ContractDiffAppearance{
		ID:                     1,
		ContractSumDiffPercent: 25.0,
		ContractCount:          5,
		FaktTradeMethod:        "Auction",
		CounterpartyBIN:        "111111111111",
		CounterpartyName:       "Partner LLC",
		Year:                   2024,
		CreatedAt:              "2024-03-20",
	}

	assert.Equal(t, int64(1), appearance.ID)
	assert.Equal(t, 25.0, appearance.ContractSumDiffPercent)
	assert.Equal(t, int32(5), appearance.ContractCount)
	assert.Equal(t, "Auction", appearance.FaktTradeMethod)
}

func TestCustomerSupplierPairAppearance(t *testing.T) {
	t.Parallel()

	appearance := company_indicators.CustomerSupplierPairAppearance{
		ID:                 1,
		Count:              15,
		CustomerPercentage: 80.5,
		SupplierPercentage: 65.2,
		CounterpartyBIN:    "222222222222",
		CounterpartyName:   "Supplier Corp",
		Year:               2024,
		CreatedAt:          "2024-01-10",
	}

	assert.Equal(t, int64(1), appearance.ID)
	assert.Equal(t, int32(15), appearance.Count)
	assert.Equal(t, 80.5, appearance.CustomerPercentage)
	assert.Equal(t, 65.2, appearance.SupplierPercentage)
}

func TestProblematicContractAppearance(t *testing.T) {
	t.Parallel()

	appearance := company_indicators.ProblematicContractAppearance{
		ID:                1,
		ContractNumberSys: "CONTRACT-2024-001",
		Crdate:            "2024-01-01",
		PayDate:           "2024-02-15",
		ActTypes:          []string{"Type1", "Type2"},
		PaySum:            500000.0,
		FaktTradeMethod:   "Tender",
		CounterpartyBIN:   "333333333333",
		CounterpartyName:  "Problem Solver Ltd",
		Year:              2024,
		CreatedAt:         "2024-02-20",
	}

	assert.Equal(t, int64(1), appearance.ID)
	assert.Equal(t, "CONTRACT-2024-001", appearance.ContractNumberSys)
	assert.Equal(t, "2024-01-01", appearance.Crdate)
	assert.Equal(t, "2024-02-15", appearance.PayDate)
	assert.Len(t, appearance.ActTypes, 2)
	assert.Equal(t, 500000.0, appearance.PaySum)
}

func TestIndicatorSummary(t *testing.T) {
	t.Parallel()

	summary := company_indicators.IndicatorSummary{
		TotalCount:                          100,
		DumpingContractsCount:               20,
		MinimalDumpingContractsCount:        15,
		ContractDiffCount:                   10,
		ContractFragmentationCount:          8,
		CustomerSupplierPairCount:           25,
		ProblematicContractsCount:           12,
		FrequentCobiddersCount:              10,
		AnomalousPricesCount:                5,
		CustomerSupplierPairYearlyCount:     15,
		FrequentCobiddersPairsCount:         6,
		FrequentCobiddersTriplesCount:       3,
		FrequentCobiddersPairsYearlyCount:   4,
		FrequentCobiddersTriplesYearlyCount: 2,
	}

	assert.Equal(t, int32(100), summary.TotalCount)
	assert.Equal(t, int32(20), summary.DumpingContractsCount)
	assert.Equal(t, int32(15), summary.MinimalDumpingContractsCount)
	assert.Equal(t, int32(10), summary.ContractDiffCount)
	assert.Equal(t, int32(8), summary.ContractFragmentationCount)
	assert.Equal(t, int32(25), summary.CustomerSupplierPairCount)
	assert.Equal(t, int32(12), summary.ProblematicContractsCount)
	assert.Equal(t, int32(10), summary.FrequentCobiddersCount)
	assert.Equal(t, int32(5), summary.AnomalousPricesCount)
}

func TestFrequentCobiddersAppearance(t *testing.T) {
	t.Parallel()

	appearance := company_indicators.FrequentCobiddersAppearance{
		ID:                     1,
		JointTenderCount:       10,
		ParticipantTotal:       50,
		ParticipantPercentage:  20.0,
		CounterpartyPercentage: 18.5,
		MaxPercentage:          22.0,
		CounterpartyBIN:        "444444444444",
		CounterpartyName:       "Cobidder Inc",
		Year:                   2024,
		CreatedAt:              "2024-04-01",
	}

	assert.Equal(t, int64(1), appearance.ID)
	assert.Equal(t, int32(10), appearance.JointTenderCount)
	assert.Equal(t, int32(50), appearance.ParticipantTotal)
	assert.Equal(t, 20.0, appearance.ParticipantPercentage)
	assert.Equal(t, 18.5, appearance.CounterpartyPercentage)
	assert.Equal(t, 22.0, appearance.MaxPercentage)
}

func TestAnomalousPricesAppearance(t *testing.T) {
	t.Parallel()

	enstruDev := 15.5
	goszakupDev := 12.3

	appearance := company_indicators.AnomalousPricesAppearance{
		ID:                   1,
		ContractID:           1001,
		RefEnstruCode:        "ENSTRU-001",
		ActualPrice:          50000.0,
		EnstruDeviationPct:   &enstruDev,
		GoszakupDeviationPct: &goszakupDev,
		CounterpartyBIN:      "555555555555",
		CounterpartyName:     "Price Anomaly Corp",
		Year:                 2024,
		CreatedAt:            "2024-05-10",
	}

	assert.Equal(t, int64(1), appearance.ID)
	assert.Equal(t, int64(1001), appearance.ContractID)
	assert.Equal(t, "ENSTRU-001", appearance.RefEnstruCode)
	assert.Equal(t, 50000.0, appearance.ActualPrice)
	assert.NotNil(t, appearance.EnstruDeviationPct)
	assert.Equal(t, 15.5, *appearance.EnstruDeviationPct)
	assert.NotNil(t, appearance.GoszakupDeviationPct)
	assert.Equal(t, 12.3, *appearance.GoszakupDeviationPct)
}

func TestAnomalousPricesAppearance_NilDeviations(t *testing.T) {
	t.Parallel()

	appearance := company_indicators.AnomalousPricesAppearance{
		ID:                   1,
		ContractID:           1001,
		ActualPrice:          50000.0,
		EnstruDeviationPct:   nil,
		GoszakupDeviationPct: nil,
	}

	assert.Nil(t, appearance.EnstruDeviationPct)
	assert.Nil(t, appearance.GoszakupDeviationPct)
}

func TestContractFragmentationAppearance(t *testing.T) {
	t.Parallel()

	appearance := company_indicators.ContractFragmentationAppearance{
		ID:               1,
		RefEnstruCode:    "ENSTRU-002",
		FaktTradeMethod:  "Single Source",
		MonthStart:       1,
		MonthEnd:         6,
		TotalSum:         3000000.0,
		AvgMonthSum:      500000.0,
		MonthsCount:      6,
		ContractCount:    12,
		CounterpartyBIN:  "666666666666",
		CounterpartyName: "Fragmented Purchases Ltd",
		Year:             2024,
		CreatedAt:        "2024-07-01",
	}

	assert.Equal(t, int64(1), appearance.ID)
	assert.Equal(t, "ENSTRU-002", appearance.RefEnstruCode)
	assert.Equal(t, "Single Source", appearance.FaktTradeMethod)
	assert.Equal(t, int32(1), appearance.MonthStart)
	assert.Equal(t, int32(6), appearance.MonthEnd)
	assert.Equal(t, 3000000.0, appearance.TotalSum)
	assert.Equal(t, 500000.0, appearance.AvgMonthSum)
	assert.Equal(t, int32(6), appearance.MonthsCount)
	assert.Equal(t, int32(12), appearance.ContractCount)
}
