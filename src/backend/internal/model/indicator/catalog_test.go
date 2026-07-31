package indicator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCatalogHasExplicitStableAccessPolicy(t *testing.T) {
	t.Parallel()

	definitions := Catalog()
	ids := make([]string, 0, len(definitions))
	adminFeatures := make(map[string]string)
	for _, definition := range definitions {
		ids = append(ids, definition.Indicator)
		require.Contains(t, []AccessPolicy{AccessPublic, AccessAdminFeature}, definition.Access)
		if definition.Access == AccessAdminFeature {
			require.NotEmpty(t, definition.FeatureFlag)
			adminFeatures[definition.Indicator] = definition.FeatureFlag
		}
	}

	assert.Equal(t, []string{
		ContractSumIncrease,
		SuperDumping,
		MinimalDumping,
		AcceleratedPayments,
		AnomalousPrices,
		ContractFragmentation,
		PartnershipIntensity,
		JointBidders,
		SeasonalYearEndSpike,
		DuplicatePlanCosts,
		UnitQuantityAnomalies,
	}, ids)
	assert.Empty(t, adminFeatures)
}

func TestViewerAccessIncludesPublishedIndicatorsAndFailsClosedForUnknown(t *testing.T) {
	t.Parallel()

	public := ViewerAccess{}
	assert.True(t, public.CanView(ContractSumIncrease))
	assert.False(t, public.CanView("FUTURE_UNCLASSIFIED_INDICATOR"))
	assert.True(t, public.CanView(SeasonalYearEndSpike))
	assert.True(t, public.CanView(DuplicatePlanCosts))
	assert.True(t, public.CanView(UnitQuantityAnomalies))
	assert.True(t, public.CanViewNational(SeasonalYearEndSpike))
	assert.True(t, public.CanViewRegion(SeasonalYearEndSpike, 1))
	assert.True(t, public.CanViewAssignedScope(SeasonalYearEndSpike))
	assert.False(t, public.CanViewNational("FUTURE_UNCLASSIFIED_INDICATOR"))
}

func TestLegacyEventCatalogUsesExportNumberingAndFailsClosed(t *testing.T) {
	t.Parallel()

	want := map[int32]struct {
		indicator string
		label     string
	}{
		1:  {ContractSumIncrease, "Увеличение суммы договора"},
		2:  {PartnershipIntensity, "Анализ интенсивности партнерства"},
		3:  {AcceleratedPayments, "Ускоренное согласование оплаты"},
		5:  {SuperDumping, "Сверх демпинговые договора"},
		6:  {MinimalDumping, "Минимальные демпинговые договора"},
		7:  {JointBidders, "Совместные участия в тендерах"},
		8:  {AnomalousPrices, "Аномальные цены"},
		9:  {ContractFragmentation, "Фрагментация договора"},
		11: {SeasonalYearEndSpike, "Сезонный всплеск в конце года"},
		12: {DuplicatePlanCosts, "Дублирование затрат в планах"},
		13: {UnitQuantityAnomalies, "Аномалии цены за единицу ТРУ"},
	}

	for eventID, expected := range want {
		definition, ok := LookupLegacyEvent(eventID)
		require.True(t, ok, "event %d", eventID)
		assert.Equal(t, expected.indicator, definition.Indicator)
		assert.Equal(t, expected.label, definition.Label)
	}
	for _, eventID := range []int32{-1, 0, 4, 10, 14, 999} {
		_, ok := LookupLegacyEvent(eventID)
		assert.False(t, ok, "event %d", eventID)
	}
}

func TestViewerAccessLegacyEventIDsIncludePublishedIndicators(t *testing.T) {
	t.Parallel()

	publicIDs := []int32{1, 5, 6, 3, 8, 9, 2, 7, 11, 12, 13}
	assert.Equal(t, publicIDs, (ViewerAccess{}).LegacyEventIDs())
}

func TestViewerAccessTaskIndicatorIDsIncludePublishedIndicators(t *testing.T) {
	t.Parallel()

	publicIDs := []string{
		ContractSumIncrease,
		SuperDumping,
		MinimalDumping,
		AcceleratedPayments,
		AnomalousPrices,
		ContractFragmentation,
		PartnershipIntensity,
		JointBidders,
		SeasonalYearEndSpike,
		DuplicatePlanCosts,
		UnitQuantityAnomalies,
	}
	assert.Equal(t, publicIDs, (ViewerAccess{}).TaskIndicatorIDs())

	for _, definition := range TaskCatalog() {
		assert.True(t, definition.Task)
	}
	assert.NotContains(t, (ViewerAccess{}).TaskIndicatorIDs(), "FUTURE_UNCLASSIFIED_INDICATOR")
}
