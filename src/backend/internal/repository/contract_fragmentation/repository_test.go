package contractfragmentation

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

func TestBuildContractFragmentationsParams(t *testing.T) {
	t.Parallel()

	filter := export.GetIndicatorFilter{
		Years:        []int32{2024, 2025},
		Months:       []int32{1, 12},
		TradeMethods: []string{"auction", "request"},
		Regions:      region.Regions{region.Astana, region.Almaty},
		TruCode:      "12.34",
		SearchText: export.SortOption{
			Customer:    "Customer name",
			CustomerBIN: "customer-bin",
			Supplier:    "Supplier name",
			ContractID:  "contract-id",
		},
		SortCriteria: []string{"cf.contract_count DESC", "cf.status ASC"},
		Offset:       20,
		Limit:        10,
	}

	params := buildContractFragmentationsParams(filter)

	assert.Equal(t, filter.Years, params.YearIds)
	assert.Equal(t, filter.Months, params.MonthIds)
	assert.Equal(t, []int32{1, 2}, params.RegionIds)
	assert.Equal(t, filter.TradeMethods, params.TradeMethodNames)
	require.NotNil(t, params.CustomerSearch)
	assert.Equal(t, "customer-bin", *params.CustomerSearch)
	require.NotNil(t, params.SupplierSearch)
	assert.Equal(t, "Supplier name", *params.SupplierSearch)
	require.NotNil(t, params.IDSearch)
	assert.Equal(t, "contract-id", *params.IDSearch)
	require.NotNil(t, params.SortField)
	assert.Equal(t, "contract_count", *params.SortField)
	require.NotNil(t, params.SortAsc)
	assert.False(t, *params.SortAsc)
	assert.Equal(t, int32(20), params.OffsetCount)
	assert.Equal(t, int32(10), params.LimitCount)

	workflowSort := buildContractFragmentationsParams(export.GetIndicatorFilter{
		SortCriteria: []string{"cf.status ASC"},
	})
	assert.Nil(t, workflowSort.SortField)
	assert.Nil(t, workflowSort.SortAsc)
}

func TestBuildContractFragmentationsParamsEmptyArraysMeanAll(t *testing.T) {
	t.Parallel()

	params := buildContractFragmentationsParams(export.GetIndicatorFilter{})

	assert.Empty(t, params.YearIds)
	assert.Empty(t, params.MonthIds)
	assert.Empty(t, params.RegionIds)
	assert.Empty(t, params.TradeMethodNames)
	assert.Nil(t, params.CustomerSearch)
	assert.Nil(t, params.SupplierSearch)
	assert.Nil(t, params.IDSearch)
	assert.Nil(t, params.SortField)
	assert.Nil(t, params.SortAsc)
}
