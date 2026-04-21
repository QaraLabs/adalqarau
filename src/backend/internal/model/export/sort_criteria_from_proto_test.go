package export_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSortCriteria_FromProto_Success(t *testing.T) {
	t.Parallel()

	input := []*pbshared.SortCriteria{
		{
			SortField: "name",
			SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
			Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		},
		{
			SortField: "date",
			SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
			Indicator: pbshared.SortIndicator_SORT_INDICATOR_ALL,
		},
	}

	var sc export.SortCriteria
	out, err := sc.FromProto(input)
	require.NoError(t, err)
	require.Len(t, out, 2)
	assert.Equal(t, "name", out[0].SortField)
	assert.Equal(t, pbshared.SortOrder_SORT_ORDER_ASC, out[0].SortOrder)
	assert.Equal(t, pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE, out[0].Indicator)
	assert.Equal(t, "date", out[1].SortField)
	assert.Equal(t, pbshared.SortOrder_SORT_ORDER_DESC, out[1].SortOrder)
	assert.Equal(t, pbshared.SortIndicator_SORT_INDICATOR_ALL, out[1].Indicator)
}

func TestSortCriteria_FromProto_ErrorOnEmptyField(t *testing.T) {
	t.Parallel()

	input := []*pbshared.SortCriteria{
		{SortField: ""},
	}

	var sc export.SortCriteria
	out, err := sc.FromProto(input)
	require.Error(t, err)
	assert.Nil(t, out)
}

func TestSortCriteria_FromProto_EmptyInput(t *testing.T) {
	t.Parallel()
	var sc export.SortCriteria
	out, err := sc.FromProto(nil)
	require.NoError(t, err)
	assert.Empty(t, out)
}
