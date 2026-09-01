package riskindicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
)

func TestSeasonalContractsAggregatesLegacyPaymentsByContract(t *testing.T) {
	t.Parallel()
	contracts := seasonalContracts([]byte(`[
		{"contract_id":10,"plan_sum":100,"plan_created_at":"2025-12-01","normalized_description":"Payment for contract ABC"},
		{"contract_id":10,"plan_sum":250,"plan_created_at":"2025-12-15","normalized_description":"Payment for contract ABC"}
	]`))
	require.Len(t, contracts, 1)
	assert.Equal(t, int64(10), contracts[0].GetContractId())
	assert.Equal(t, "ABC", contracts[0].GetContractNumberSys())
	assert.Equal(t, 350.0, contracts[0].GetPaymentSum())
	require.Len(t, contracts[0].GetPayments(), 2)
}

func TestSeasonalContractsReadsTypedEvidence(t *testing.T) {
	t.Parallel()
	contracts := seasonalContracts([]byte(`[{"contract_id":12,"contract_number_sys":"XYZ","payment_sum":90,"payments":[{"sum":40,"date":"2025-12-01"},{"sum":50,"date":"2025-12-02"}]}]`))
	require.Len(t, contracts, 1)
	assert.Equal(t, "XYZ", contracts[0].GetContractNumberSys())
	assert.Equal(t, 90.0, contracts[0].GetPaymentSum())
}

func TestRoadmapEvidenceDoesNotExposeContactValue(t *testing.T) {
	t.Parallel()
	evidence := roadmapEvidence(indicatormodel.RoadmapSignal{
		Indicator:    indicatormodel.KeySharedSupplierContacts,
		CountMetrics: map[string]int64{"supplier_count": 3},
	})
	assert.Equal(t, "Общий контакт обнаружен у 3 поставщиков", evidence)
	assert.NotContains(t, evidence, "@")
}

func TestRoadmapEvidenceUsesSupplierContractCount(t *testing.T) {
	t.Parallel()
	evidence := roadmapEvidence(indicatormodel.RoadmapSignal{
		Indicator:    indicatormodel.KeyDirectAwardConcentration,
		ShareMetrics: map[string]float64{"supplier_share": 0.75},
		CountMetrics: map[string]int64{"supplier_contract_count": 3, "direct_contract_count": 8},
	})
	assert.Contains(t, evidence, "его договоров: 3")
	assert.Contains(t, evidence, "прямых договоров категории: 8")
}

func TestEvidenceListParsesProcessingEvidenceArrays(t *testing.T) {
	t.Parallel()
	items := evidenceList([]byte(`[{"contract_id":42,"contract_plan_id":7,"ref_enstru_code":"123","ref_enstru_name":"Cable","ref_units_code":"M","plan_quantity":1000,"plan_price":25,"plan_sum":25000,"prepayment":5000,"plan_created_at":"2026-01-02"}]`))
	require.Len(t, items, 1)
	item := items[0]
	assert.Equal(t, int64(42), item.GetContractId())
	assert.Equal(t, int64(7), item.GetContractPlanId())
	assert.Equal(t, "123", item.GetRefEnstruCode())
	assert.Equal(t, "Cable", item.GetRefEnstruName())
	assert.Equal(t, "M", item.GetRefUnitsCode())
	assert.Equal(t, 1000.0, item.GetPlanQuantity())
	assert.Equal(t, 25.0, item.GetPlanPrice())
	assert.Equal(t, 25000.0, item.GetPlanSum())
	assert.Equal(t, 5000.0, item.GetPrepayment())
}

func TestDuplicatePriceUsesTotalDuplicateCost(t *testing.T) {
	t.Parallel()
	assert.Equal(t, 12500.0, duplicatePrice(25000, 2))
	assert.Zero(t, duplicatePrice(25000, 0))
}
