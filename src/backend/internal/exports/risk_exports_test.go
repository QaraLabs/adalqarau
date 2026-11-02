package exports

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

func TestRiskExportFilterPreservesStoredFilters(t *testing.T) {
	filter := riskExportFilter(export.GetIndicatorFilter{
		Years: []int32{2025}, Months: []int32{12}, TradeMethods: []string{"auction"},
		Regions: region.Regions{region.Astana}, TruCode: "12.34",
		SortCriteria: []string{"ZSCORE DESC NULLS LAST"},
		SearchText: export.SortOption{
			Customer: "customer", CustomerBIN: "123", Supplier: "supplier", SupplierBIN: "456",
			ID: "77", ContractID: "88", TenderID: "99",
		},
	}, "unit")

	assert.Equal(t, []int32{2025}, filter.Years)
	assert.Equal(t, []int32{12}, filter.Months)
	assert.Equal(t, []string{"auction"}, filter.TradeMethods)
	assert.Equal(t, []int32{1}, filter.RegionIDs)
	require.NotNil(t, filter.TruCode)
	assert.Equal(t, "12.34", *filter.TruCode)
	require.NotNil(t, filter.IDSearchID)
	assert.Equal(t, int64(77), *filter.IDSearchID)
	require.NotNil(t, filter.ContractID)
	assert.Equal(t, "88", *filter.ContractID)
	require.NotNil(t, filter.TenderID)
	assert.Equal(t, "99", *filter.TenderID)
	require.NotNil(t, filter.SortField)
	assert.Equal(t, "ZSCORE", *filter.SortField)
	require.NotNil(t, filter.SortAsc)
	assert.False(t, *filter.SortAsc)
}

func TestSuspiciousExportFilterKeepsNamesAndBINsSeparate(t *testing.T) {
	t.Parallel()

	filter := suspiciousExportFilter(export.GetIndicatorFilter{SearchText: export.SortOption{
		Customer: "customer", CustomerBIN: "customer-bin",
		Supplier: "supplier", SupplierBIN: "supplier-bin",
	}})

	assert.Equal(t, "customer", filter.CustomerName)
	assert.Equal(t, "customer-bin", filter.CustomerBIN)
	assert.Equal(t, "supplier", filter.SupplierName)
	assert.Equal(t, "supplier-bin", filter.SupplierBIN)
}

func TestSuspiciousExportFilterCarriesDateAndStatusFilters(t *testing.T) {
	from := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	through := time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC)
	filter := suspiciousExportFilter(export.GetIndicatorFilter{
		SuspiciousFromDate: &from, SuspiciousToDate: &through,
		SuspiciousStatusIDs: []int64{190, 290, 310},
	})
	assert.Equal(t, &from, filter.FromDate)
	assert.Equal(t, &through, filter.ToDate)
	assert.Equal(t, []int64{190, 290, 310}, filter.StatusIDs)
}

func TestStreamPagedRiskExportPreservesRequestedSort(t *testing.T) {
	var offsets []int32
	sortField, sortAsc := "ZSCORE", false
	fetch := func(_ context.Context, filter indicator.RiskListFilter) ([]int, int64, error) {
		offsets = append(offsets, filter.Offset)
		require.NotNil(t, filter.SortField)
		assert.Equal(t, "ZSCORE", *filter.SortField)
		require.NotNil(t, filter.SortAsc)
		assert.False(t, *filter.SortAsc)
		switch filter.Offset {
		case 0:
			return make([]int, filter.Limit), int64(filter.Limit + 1), nil
		case allIndicatorsExportBatchSize:
			return []int{1}, int64(filter.Limit + 1), nil
		default:
			return nil, int64(filter.Limit + 1), nil
		}
	}
	var yielded int
	err := streamPagedRiskExport(t.Context(), indicator.RiskListFilter{SortField: &sortField, SortAsc: &sortAsc}, export.GetIndicatorFilter{IsFetchAll: true}, fetch, func(batch []int) error {
		yielded += len(batch)
		return nil
	})

	require.NoError(t, err)
	assert.Equal(t, []int32{0, allIndicatorsExportBatchSize, allIndicatorsExportBatchSize + 1}, offsets)
	assert.Equal(t, int(allIndicatorsExportBatchSize)+1, yielded)
}

func TestStreamSortedOffsetExportBatchesPreservesRequestedSort(t *testing.T) {
	request := export.GetIndicatorFilter{
		IsFetchAll:   true,
		SortCriteria: []string{"dc.dumping_percentage DESC NULLS LAST"},
	}
	var calls int
	err := streamSortedOffsetExportBatches(t.Context(), request,
		func(_ context.Context, filter export.GetIndicatorFilter) ([]int, int64, error) {
			calls++
			assert.Equal(t, request.SortCriteria, filter.SortCriteria)
			if calls == 1 {
				return []int{1, 2}, 2, nil
			}
			return nil, 2, nil
		},
		func([]int) error { return nil },
	)

	require.NoError(t, err)
	assert.Equal(t, 2, calls, "a short batch is not the end of a list")
}

func TestRiskExportCoversOnlyTheRequestedPage(t *testing.T) {
	t.Parallel()
	var offsets []int32
	fetch := func(_ context.Context, filter indicator.RiskListFilter) ([]int, int64, error) {
		offsets = append(offsets, filter.Offset)
		return make([]int, filter.Limit), 0, nil
	}
	var yielded int
	err := streamPagedRiskExport(t.Context(), indicator.RiskListFilter{}, export.GetIndicatorFilter{Offset: 200, Limit: 100}, fetch, func(batch []int) error {
		yielded += len(batch)
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, 100, yielded)
	assert.Equal(t, []int32{200}, offsets)
}
