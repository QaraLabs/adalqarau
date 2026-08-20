package home

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIndicatorCatalogParams(t *testing.T) {
	t.Parallel()

	ids, labels := IndicatorCatalogParams()
	require.Equal(t, []string{
		IndicatorContractSumIncrease,
		IndicatorSuperDumping,
		IndicatorMinimalDumping,
		IndicatorAcceleratedPayments,
		IndicatorAnomalousPrices,
		IndicatorContractFragmentation,
		IndicatorPartnershipIntensity,
		IndicatorJointBidders,
		IndicatorSeasonalYearEndSpike,
		IndicatorDuplicatePlanCosts,
		IndicatorUnitQuantityAnomalies,
		IndicatorDirectAwardConcentration,
		IndicatorRepeatedNeed,
		IndicatorMultiSupplierFragmentation,
		IndicatorPaymentWithoutAct,
		IndicatorSharedSupplierContacts,
		IndicatorAnomalousPrepayment,
	}, ids)
	require.Len(t, labels, len(ids))
	assert.Equal(t, IndicatorContractSumIncrease, ids[0])
	assert.Equal(t, "Рост суммы договора после заключения", labels[0])
	assert.Equal(t, IndicatorPartnershipIntensity, ids[6])
	assert.Equal(t, IndicatorJointBidders, ids[7])
	assert.Equal(t, IndicatorAnomalousPrepayment, ids[len(ids)-1])

	ids[0] = "changed"
	freshIDs, _ := IndicatorCatalogParams()
	assert.Equal(t, IndicatorContractSumIncrease, freshIDs[0])
}
