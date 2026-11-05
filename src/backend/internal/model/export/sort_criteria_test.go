package export_test

import (
	"encoding/json"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSortCriteriaJSONCompatibility(t *testing.T) {
	t.Parallel()

	stored := []byte(`{"sort_field":"ACTUAL_PRICE","sort_order":2,"indicator":7}`)
	var criteria export.SortCriteria
	require.NoError(t, json.Unmarshal(stored, &criteria))
	assert.Equal(t, export.SortCriteria{
		SortField: "ACTUAL_PRICE",
		SortOrder: export.SortOrderDescending,
		Indicator: export.SortIndicatorAnomalousPrices,
	}, criteria)

	encoded, err := json.Marshal(criteria)
	require.NoError(t, err)
	assert.JSONEq(t, string(stored), string(encoded))
}

func TestSortEnumValuesRemainWireCompatible(t *testing.T) {
	t.Parallel()

	assert.Equal(t, int32(0), int32(export.SortOrderUnspecified))
	assert.Equal(t, int32(1), int32(export.SortOrderAscending))
	assert.Equal(t, int32(2), int32(export.SortOrderDescending))
	assert.Equal(t, int32(7), int32(export.SortIndicatorAnomalousPrices))
	assert.Equal(t, int32(19), int32(export.SortIndicatorSharedSupplierContacts))
	assert.Equal(t, int32(99), int32(export.SortIndicatorAll))
}
