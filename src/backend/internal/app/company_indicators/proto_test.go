package companyindicators

import (
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	companyindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIndicatorTypeMappings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		transport pbshared.SortIndicator
		domain    companyindicatorsmodel.IndicatorType
	}{
		{name: "unspecified", transport: pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED, domain: companyindicatorsmodel.IndicatorUnspecified},
		{name: "all", transport: pbshared.SortIndicator_SORT_INDICATOR_ALL, domain: companyindicatorsmodel.IndicatorAll},
		{name: "super dumping", transport: pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING, domain: companyindicatorsmodel.IndicatorSuperDumping},
		{name: "minimal dumping", transport: pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING, domain: companyindicatorsmodel.IndicatorMinimalDumping},
		{name: "contract sum increase", transport: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE, domain: companyindicatorsmodel.IndicatorContractSumIncrease},
		{name: "contract fragmentation", transport: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION, domain: companyindicatorsmodel.IndicatorContractFragmentation},
		{name: "partnership intensity", transport: pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY, domain: companyindicatorsmodel.IndicatorPartnershipIntensity},
		{name: "accelerated payments", transport: pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS, domain: companyindicatorsmodel.IndicatorAcceleratedPayments},
		{name: "joint bidders", transport: pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS, domain: companyindicatorsmodel.IndicatorJointBidders},
		{name: "anomalous prices", transport: pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES, domain: companyindicatorsmodel.IndicatorAnomalousPrices},
		{name: "seasonal spike", transport: pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE, domain: companyindicatorsmodel.IndicatorSeasonalYearEndSpike},
		{name: "duplicate plan costs", transport: pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS, domain: companyindicatorsmodel.IndicatorDuplicatePlanCosts},
		{name: "unit quantity anomalies", transport: pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES, domain: companyindicatorsmodel.IndicatorUnitQuantityAnomalies},
		{name: "direct award", transport: pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION, domain: companyindicatorsmodel.IndicatorDirectAwardConcentration},
		{name: "repeated need", transport: pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED, domain: companyindicatorsmodel.IndicatorRepeatedNeed},
		{name: "multi supplier fragmentation", transport: pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION, domain: companyindicatorsmodel.IndicatorMultiSupplierFragmentation},
		{name: "payment without act", transport: pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT, domain: companyindicatorsmodel.IndicatorPaymentWithoutAct},
		{name: "shared contacts", transport: pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS, domain: companyindicatorsmodel.IndicatorSharedSupplierContacts},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, supported := toDomainIndicatorType(tt.transport)
			assert.True(t, supported)
			assert.Equal(t, tt.domain, got)
			assert.Equal(t, tt.transport, toProtoIndicatorType(tt.domain))
		})
	}

	for _, unsupported := range []pbshared.SortIndicator{
		pbshared.SortIndicator_SORT_INDICATOR_SUSPICIOUS_CONTRACTS,
		pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_CONTRACT_DELTA,
		pbshared.SortIndicator(999),
	} {
		got, supported := toDomainIndicatorType(unsupported)
		assert.False(t, supported)
		assert.Equal(t, companyindicatorsmodel.IndicatorUnspecified, got)
	}
	assert.Equal(t, pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED, toProtoIndicatorType(companyindicatorsmodel.IndicatorType("unknown")))
}

func TestToGenerateReportCommand(t *testing.T) {
	t.Parallel()

	command, err := toGenerateReportCommand(&pb.GenerateCompanyReportRequest{
		Bin: "000000000001",
		Body: &pb.GenerateCompanyReportBody{
			Year: new(int32(2024)),
			Indicators: []pbshared.SortIndicator{
				pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
				pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			},
		},
	})
	require.NoError(t, err)

	assert.Equal(t, "000000000001", command.BIN)
	assert.Equal(t, int32(2024), command.Year)
	assert.Equal(t, []companyindicatorsmodel.IndicatorType{
		companyindicatorsmodel.IndicatorSuperDumping,
		companyindicatorsmodel.IndicatorAnomalousPrices,
	}, command.Indicators)

	empty, err := toGenerateReportCommand(&pb.GenerateCompanyReportRequest{Bin: "000000000002"})
	require.NoError(t, err)
	assert.Equal(t, "000000000002", empty.BIN)
	assert.Zero(t, empty.Year)
	assert.Empty(t, empty.Indicators)
}

func TestToGenerateReportCommandRejectsUnknownIndicator(t *testing.T) {
	t.Parallel()

	command, err := toGenerateReportCommand(&pb.GenerateCompanyReportRequest{
		Body: &pb.GenerateCompanyReportBody{Indicators: []pbshared.SortIndicator{pbshared.SortIndicator(999)}},
	})

	require.Error(t, err)
	assert.Empty(t, command)
}

func TestToProtoCompanyIndicatorsResult(t *testing.T) {
	t.Parallel()

	result := &companyindicatorsservice.GetCompanyIndicatorsResult{
		Company: &company.Company{BIN: "123", NameRu: "Компания", FullNameRu: "Полное имя", PID: 7, CountryCode: "KZ", Year: 2020, Customer: 1, Supplier: 1},
		Appearances: []companyindicatorsmodel.IndicatorAppearance{{
			ID: 1, IndicatorType: companyindicatorsmodel.IndicatorSuperDumping,
			Role:            companyindicatorsmodel.CompanyRoleSupplier,
			CounterpartyBIN: "987", CounterpartyName: "Контрагент", Year: 2024,
			Details: companyindicatorsmodel.DumpingContractAppearance{
				DumpingPercentage: 15.5, TotalPlannedSum: 100, TotalContractSum: 84.5,
			},
		}},
		Page: companyindicatorsservice.PageDescriptor{CurrentPage: 2, TotalPages: 3, TotalCount: 5, CurrentLimit: 2},
	}

	got := toProtoCompanyIndicatorsResult(result)

	assert.Equal(t, "123", got.GetCompany().GetBin())
	assert.Equal(t, "KZ", got.GetCompany().GetCountryCode())
	assert.Equal(t, int32(2020), got.GetCompany().GetRegistrationYear())
	assert.True(t, got.GetCompany().GetIsCustomer())
	assert.True(t, got.GetCompany().GetIsSupplier())
	assert.Equal(t, int32(5), got.GetPage().GetTotalCount())
	require.Len(t, got.GetAppearances(), 1)
	appearance := got.GetAppearances()[0]
	assert.Equal(t, pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING, appearance.GetIndicatorType())
	assert.Equal(t, pb.CompanyRole_COMPANY_ROLE_SUPPLIER, appearance.GetRole())
	assert.Equal(t, "Контрагент", appearance.GetCounterparty().GetName())
	assert.InDelta(t, 15.5, appearance.GetDetails().GetDumpingContract().GetDumpingPercentage(), 0.001)
}

func TestToProtoIndicatorDetailsCarriesSignalMetrics(t *testing.T) {
	t.Parallel()

	details := toProtoIndicatorDetails(companyindicatorsmodel.SignalMetricsAppearance{
		RefEnstruCode: "802010.000.000003",
		Amounts:       map[string]float64{"contract_sum": 18_000_000, "paid_sum": 18_000_000},
		Shares:        map[string]float64{"paid_share": 1},
		Counts:        map[string]int64{"contract_count": 2},
	})

	metrics := details.GetSignalMetrics()
	require.NotNil(t, metrics)
	assert.Nil(t, details.GetDumpingContract())
	assert.Equal(t, "802010.000.000003", metrics.GetRefEnstruCode())
	assert.Equal(t, map[string]float64{"contract_sum": 18_000_000, "paid_sum": 18_000_000}, metrics.GetAmounts())
	assert.Equal(t, map[string]float64{"paid_share": 1}, metrics.GetShares())
	assert.Equal(t, map[string]int64{"contract_count": 2}, metrics.GetCounts())
}

func TestToProtoCompanyIndicatorsSummaryResult(t *testing.T) {
	t.Parallel()

	result := &companyindicatorsservice.GetCompanyIndicatorsSummaryResult{
		Company: &company.Company{BIN: "123", NameRu: "Компания"},
		Summary: &companyindicatorsmodel.IndicatorSummary{
			TotalCount: 4,
			IndicatorStats: []companyindicatorsmodel.IndicatorSummaryStat{{
				IndicatorType:     companyindicatorsmodel.IndicatorJointBidders,
				SelectedYearCount: 2,
			}},
		},
		Risk: &companyindicatorsmodel.RiskSummary{RiskScore: 42, RiskLevel: "medium"},
	}

	got := toProtoCompanyIndicatorsSummaryResult(result)

	assert.Equal(t, int32(4), got.GetSummary().GetTotalCount())
	require.Len(t, got.GetSummary().GetIndicatorStats(), 1)
	assert.Equal(t, pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS, got.GetSummary().GetIndicatorStats()[0].GetIndicatorType())
	assert.Equal(t, pb.RiskLevel_RISK_LEVEL_MEDIUM, got.GetRisk().GetRiskLevel())
	assert.Equal(t, int32(42), got.GetCompany().GetRiskScore())
}

func TestToProtoSearchCompaniesResultPreservesWireFields(t *testing.T) {
	t.Parallel()

	lastUpdated := time.Date(2026, 8, 31, 12, 30, 0, 0, time.UTC)
	got := toProtoSearchCompaniesResult(&companyindicatorsmodel.SearchCompaniesResult{
		Companies: []companyindicatorsmodel.CompanyWithIndicatorCounts{{
			BIN: "123456789012", NameRu: "Компания", RiskScore: 73, RiskLevel: "high",
			SeasonalYearEndSpike: 3, SharedSupplierContacts: 2, TotalCount: 5,
		}},
		TotalCount: 21, Page: 2, Limit: 10, TotalPages: 3, LastUpdated: &lastUpdated,
	})

	require.Len(t, got.GetCompanies(), 1)
	company := got.GetCompanies()[0]
	assert.Equal(t, "123456789012", company.GetCompany().GetBin())
	assert.Equal(t, pb.RiskLevel_RISK_LEVEL_HIGH, company.GetCompany().GetRiskLevel())
	assert.Equal(t, int32(3), company.GetIndicatorCounts().GetSeasonalYearEndSpike())
	assert.Equal(t, int32(2), company.GetIndicatorCounts().GetSharedSupplierContacts())
	assert.Equal(t, int32(5), company.GetTotalIndicatorCount())
	assert.Equal(t, int32(2), got.GetPage().GetCurrentPage())
	assert.Equal(t, int32(3), got.GetPage().GetTotalPages())
	assert.Equal(t, int32(21), got.GetPage().GetTotalCount())
	assert.Equal(t, int32(10), got.GetPage().GetCurrentLimit())
	assert.True(t, got.GetLastUpdated().AsTime().Equal(lastUpdated))
}

func TestToDomainSearchIndicatorsPreservesNonEmptyUnknownSelection(t *testing.T) {
	t.Parallel()

	got := toDomainSearchIndicators([]pbshared.SortIndicator{pbshared.SortIndicator(999)})

	require.Len(t, got, 1)
	assert.Equal(t, companyindicatorsmodel.IndicatorUnspecified, got[0])
}

func TestToProtoUserReportsMapsPublicMetadataAndAllCounts(t *testing.T) {
	t.Parallel()

	reportDate := time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC)
	createdAt := time.Date(2026, 8, 31, 12, 0, 0, 0, time.UTC)
	got := toProtoUserReports([]companyindicatorsmodel.UserReportResult{{
		ID: 42, BIN: "123", ReportDate: reportDate, IndicatorsScope: "all",
		URL: "https://download", CreatedAt: createdAt, CompanyName: "Компания",
		IndicatorCounts: companyindicatorsmodel.IndicatorCounts{
			ContractSumIncrease: 1, PartnershipIntensity: 2, AcceleratedPayments: 3,
			SuperDumping: 4, MinimalDumping: 5, JointBidders: 6, AnomalousPrices: 7,
			ContractFragmentation: 8, SeasonalYearEndSpike: 9, DuplicatePlanCosts: 10,
			UnitQuantityAnomalies: 11, DirectAwardConcentration: 12, RepeatedNeed: 13,
			MultiSupplierFragmentation: 14, PaymentWithoutAct: 15,
			SharedSupplierContacts: 16,
		},
	}})

	require.Len(t, got.GetReports(), 1)
	report := got.GetReports()[0]
	assert.Equal(t, int64(42), report.GetId())
	assert.Equal(t, "Компания", report.GetCompanyName())
	assert.True(t, report.GetReportDate().AsTime().Equal(reportDate))
	assert.True(t, report.GetCreatedAt().AsTime().Equal(createdAt))
	assert.Equal(t, &pb.IndicatorCounts{
		ContractSumIncrease: 1, PartnershipIntensity: 2, AcceleratedPayments: 3,
		SuperDumping: 4, MinimalDumping: 5, JointBidders: 6, AnomalousPrices: 7,
		ContractFragmentation: 8, SeasonalYearEndSpike: 9, DuplicatePlanCosts: 10,
		UnitQuantityAnomalies: 11, DirectAwardConcentration: 12, RepeatedNeed: 13,
		MultiSupplierFragmentation: 14, PaymentWithoutAct: 15,
		SharedSupplierContacts: 16,
	}, report.GetIndicatorCounts())
}
