package companyindicators

import (
	"testing"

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
		{name: "anomalous prepayment", transport: pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT, domain: companyindicatorsmodel.IndicatorAnomalousPrepayment},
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

func TestToProtoCompanyIndicatorsResult(t *testing.T) {
	t.Parallel()

	result := &companyindicatorsservice.GetCompanyIndicatorsResult{
		Company: &company.Company{BIN: "123", NameRu: "Компания", FullNameRu: "Полное имя", PID: 7},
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
	assert.Equal(t, int32(5), got.GetPage().GetTotalCount())
	require.Len(t, got.GetAppearances(), 1)
	appearance := got.GetAppearances()[0]
	assert.Equal(t, pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING, appearance.GetIndicatorType())
	assert.Equal(t, pb.CompanyRole_COMPANY_ROLE_SUPPLIER, appearance.GetRole())
	assert.Equal(t, "Контрагент", appearance.GetCounterparty().GetName())
	assert.InDelta(t, 15.5, appearance.GetDetails().GetDumpingContract().GetDumpingPercentage(), 0.001)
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
