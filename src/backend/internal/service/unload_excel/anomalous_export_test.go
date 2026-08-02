package unloadexcel

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	shared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnomalousExportParamsPreserveListFiltersAndSort(t *testing.T) {
	t.Parallel()

	minDeviation, maxDeviation := 25.0, 80.0
	filter := export.GetIndicatorFilter{
		Limit: 1000, Offset: 2000,
		Years: []int32{2023, 2024}, Months: []int32{1, 6},
		TradeMethods: []string{"auction", "competition"},
		Regions:      region.Regions{region.Aktobe, region.Atyrau},
		SearchText: export.SortOption{
			Customer: "customer", CustomerBIN: "customer-bin", Supplier: "supplier",
			SupplierBIN: "supplier-bin", ID: "42", ContractID: "contract-42",
		},
		TruCode: "01.11", DeviationType: 1,
		MinDeviation: &minDeviation, MaxDeviation: &maxDeviation,
		Sort: &shared.SortCriteria{
			Indicator: shared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			SortField: "ACTUAL_PRICE", SortOrder: shared.SortOrder_SORT_ORDER_DESC,
		},
	}

	params := anomalousExportParams(filter)

	assert.Equal(t, 3, params.Page)
	assert.Equal(t, 1000, params.Limit)
	assert.Equal(t, filter.Years, params.Years)
	assert.Equal(t, filter.Months, params.Months)
	assert.Equal(t, filter.TradeMethods, params.TradeMethods)
	assert.Equal(t, []int{int(region.Aktobe), int(region.Atyrau)}, params.Regions)
	assert.Equal(t, filter.SearchText.Customer, params.CustomerSearch)
	assert.Equal(t, filter.SearchText.CustomerBIN, params.CustomerBIN)
	assert.Equal(t, filter.SearchText.Supplier, params.SupplierSearch)
	assert.Equal(t, filter.SearchText.SupplierBIN, params.SupplierBIN)
	assert.Equal(t, filter.SearchText.ID, params.IDSearch)
	assert.Equal(t, filter.SearchText.ContractID, params.ContractID)
	require.NotNil(t, params.TruCode)
	assert.Equal(t, filter.TruCode, *params.TruCode)
	assert.Equal(t, filter.MinDeviation, params.MinDeviation)
	assert.Equal(t, filter.MaxDeviation, params.MaxDeviation)
	require.NotNil(t, params.DeviationType)
	assert.Equal(t, int(filter.DeviationType), *params.DeviationType)
	require.NotNil(t, params.SortField)
	require.NotNil(t, params.SortOrder)
	assert.Equal(t, "ACTUAL_PRICE", *params.SortField)
	assert.Equal(t, "DESC", *params.SortOrder)
}

func TestAnomalousExportParamsDefaultsLegacyZeroLimit(t *testing.T) {
	t.Parallel()

	params := anomalousExportParams(export.GetIndicatorFilter{})

	assert.Equal(t, 1, params.Page)
	assert.Equal(t, int(allIndicatorsExportBatchSize), params.Limit)
}
