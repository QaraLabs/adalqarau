package exports

import (
	"context"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStreamKeysetExportBatchesIsBoundedCompleteAndOrdered(t *testing.T) {
	t.Parallel()

	const total = 9001
	var (
		limits  []int32
		cursors []int64
		got     []int64
	)
	fetch := func(_ context.Context, _ export.GetIndicatorFilter, afterID int64, limit int32) ([]int64, error) {
		limits = append(limits, limit)
		cursors = append(cursors, afterID)
		end := min(afterID+int64(limit), total)
		batch := make([]int64, 0, end-afterID)
		for id := afterID + 1; id <= end; id++ {
			batch = append(batch, id)
		}
		return batch, nil
	}

	err := streamKeysetExportBatches(t.Context(), export.GetIndicatorFilter{}, fetch, func(id int64) int64 { return id }, func(batch []int64) error {
		got = append(got, batch...)
		return nil
	})
	require.NoError(t, err)
	require.Len(t, got, total)
	for index := range total {
		assert.Equal(t, int64(index+1), got[index])
	}
	assert.Equal(t, []int64{0, 4000, 8000, 9001}, cursors, "only an empty batch ends a list")
	assert.Equal(t, []int32{4000, 4000, 4000, 4000}, limits)
}

// countingSource records whether an export read its list in one pass or as
// pages.
type countingSource struct {
	lists, streams int
	filter         export.GetIndicatorFilter
}

func (s *countingSource) List(_ context.Context, filter export.GetIndicatorFilter) ([]int, int64, error) {
	s.lists++
	if filter.Offset > 0 {
		return nil, 0, nil
	}
	return []int{1, 2}, 2, nil
}

func (s *countingSource) Stream(_ context.Context, filter export.GetIndicatorFilter, size int, yield func([]int) error) error {
	s.streams++
	s.filter = filter
	if err := yield(make([]int, size)); err != nil {
		return err
	}
	return yield([]int{1})
}

func TestIndicatorExportReadsAWholeListInOnePass(t *testing.T) {
	t.Parallel()
	whole := &countingSource{}
	exported := 0
	err := streamIndicatorExport(t.Context(), export.GetIndicatorFilter{IsFetchAll: true}, IndicatorExportSource[int](whole), func(batch []int) error {
		exported += len(batch)
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, whole.streams)
	assert.Zero(t, whole.lists, "no page and no count")
	assert.True(t, whole.filter.ForWorkbook, "rows are completed for the workbook")
	assert.Equal(t, int(allIndicatorsExportBatchSize)+1, exported)

	window := &countingSource{}
	err = streamIndicatorExport(t.Context(), export.GetIndicatorFilter{Limit: 2}, IndicatorExportSource[int](window), func([]int) error { return nil })
	require.NoError(t, err)
	assert.Zero(t, window.streams, "a requested window is read as a page")
	assert.Equal(t, 1, window.lists)
}

// pastTheOldCap is more rows than the 1,000,000 fetch-all exports used to stop at.
const pastTheOldCap = 1_004_500

func TestFetchAllDoesNotStopAtAMillionRows(t *testing.T) {
	t.Parallel()
	fetch := func(_ context.Context, filter export.GetIndicatorFilter) ([]int, int64, error) {
		return make([]int, min(int(filter.Limit), pastTheOldCap-int(filter.Offset))), 0, nil
	}
	exported := 0
	err := streamSortedOffsetExportBatches(t.Context(), export.GetIndicatorFilter{IsFetchAll: true}, fetch, func(batch []int) error {
		exported += len(batch)
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, pastTheOldCap, exported)
}

func TestRiskFetchAllDoesNotStopAtAMillionRows(t *testing.T) {
	t.Parallel()
	fetch := func(_ context.Context, filter indicator.RiskListFilter) ([]int, int64, error) {
		return make([]int, min(int(filter.Limit), pastTheOldCap-int(filter.Offset))), 0, nil
	}
	exported := 0
	err := streamPagedRiskExport(t.Context(), indicator.RiskListFilter{}, export.GetIndicatorFilter{IsFetchAll: true}, fetch, func(batch []int) error {
		exported += len(batch)
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, pastTheOldCap, exported)
}

func TestExportWindowOfFetchAllHasNoRowLimit(t *testing.T) {
	t.Parallel()
	exported := 0
	yield := limitBatchSourceRows(func() int {
		_, rows := exportWindow(export.GetIndicatorFilter{IsFetchAll: true, Limit: 10})
		return int(rows)
	}(), func(batch []int) error {
		exported += len(batch)
		return nil
	})
	for range 3 {
		require.NoError(t, yield(make([]int, 500_000)))
	}
	require.Equal(t, 1_500_000, exported, "suspicious contracts page through this")
}

// clampedRows is what a reader that caps a batch at 1,000 rows returns from a
// list of total rows, as anomalous prices once did.
func clampedRows(offset, total int) []int {
	return make([]int, max(min(1000, total-offset), 0))
}

func TestAShortBatchDoesNotEndAnExport(t *testing.T) {
	t.Parallel()
	const total = 2500
	count := func(t *testing.T, stream func(yield func([]int) error) error) {
		t.Helper()
		exported := 0
		require.NoError(t, stream(func(batch []int) error {
			exported += len(batch)
			return nil
		}))
		require.Equal(t, total, exported)
	}

	t.Run("sorted lists", func(t *testing.T) {
		count(t, func(yield func([]int) error) error {
			return streamSortedOffsetExportBatches(t.Context(), export.GetIndicatorFilter{IsFetchAll: true},
				func(_ context.Context, filter export.GetIndicatorFilter) ([]int, int64, error) {
					return clampedRows(int(filter.Offset), total), 0, nil
				}, yield)
		})
	})
	t.Run("risk and roadmap lists", func(t *testing.T) {
		count(t, func(yield func([]int) error) error {
			return streamPagedRiskExport(t.Context(), indicator.RiskListFilter{}, export.GetIndicatorFilter{IsFetchAll: true},
				func(_ context.Context, filter indicator.RiskListFilter) ([]int, int64, error) {
					return clampedRows(int(filter.Offset), total), 0, nil
				}, yield)
		})
	})
	t.Run("all-indicators sheets", func(t *testing.T) {
		count(t, func(yield func([]int) error) error {
			next := 0
			return streamKeysetExportBatches(t.Context(), export.GetIndicatorFilter{},
				func(_ context.Context, _ export.GetIndicatorFilter, _ int64, _ int32) ([]int, error) {
					batch := clampedRows(next, total)
					next += len(batch)
					for index := range batch {
						batch[index] = next - len(batch) + index + 1
					}
					return batch, nil
				}, func(id int) int64 { return int64(id) }, yield)
		})
	})
	t.Run("contracts sheet", func(t *testing.T) {
		exported := 0
		err := streamContractExportBatches(t.Context(), export.GetIndicatorFilter{},
			func(_ context.Context, _ export.GetIndicatorFilter, afterID int64, _ int32) ([]contract.Contract, error) {
				batch := make([]contract.Contract, len(clampedRows(int(afterID), total)))
				for index := range batch {
					batch[index].ID = afterID + int64(index) + 1
				}
				return batch, nil
			}, func(batch []contract.Contract) error {
				exported += len(batch)
				return nil
			})
		require.NoError(t, err)
		require.Equal(t, total, exported)
	})
	t.Run("payments sheet", func(t *testing.T) {
		exported := 0
		err := streamContractPaymentExportBatches(t.Context(), export.GetIndicatorFilter{},
			func(_ context.Context, _ export.GetIndicatorFilter, afterContract, _ int64, _ int32) ([]contract.Payment, error) {
				batch := make([]contract.Payment, len(clampedRows(int(afterContract), total)))
				for index := range batch {
					batch[index].ContractID = afterContract + int64(index) + 1
				}
				return batch, nil
			}, func(batch []contract.Payment) error {
				exported += len(batch)
				return nil
			})
		require.NoError(t, err)
		require.Equal(t, total, exported)
	})
}

func TestAPageOfASortedListStaysAPage(t *testing.T) {
	t.Parallel()
	fetch := func(_ context.Context, filter export.GetIndicatorFilter) ([]int, int64, error) {
		require.Equal(t, int32(4500), filter.Offset)
		return make([]int, filter.Limit), 0, nil
	}
	exported := 0
	err := streamSortedOffsetExportBatches(t.Context(), export.GetIndicatorFilter{Offset: 4500, Limit: 25}, fetch, func(batch []int) error {
		exported += len(batch)
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, 25, exported)
}

func TestStreamKeysetExportBatchesHonorsCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	calls := 0
	err := streamKeysetExportBatches(ctx, export.GetIndicatorFilter{}, func(_ context.Context, _ export.GetIndicatorFilter, afterID int64, limit int32) ([]int64, error) {
		calls++
		batch := make([]int64, limit)
		for index := range batch {
			batch[index] = afterID + int64(index) + 1
		}
		return batch, nil
	}, func(id int64) int64 { return id }, func(_ []int64) error {
		cancel()
		return nil
	})
	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, 1, calls)
}

func TestPlanAllIndicatorsRequestsPreservesBaseAndClearsIndicatorSorts(t *testing.T) {
	t.Parallel()

	requests := planAllIndicatorsRequests(export.GetIndicatorFilter{
		Page: 3, Limit: 50, SortCriteria: []string{"custom DESC"}, Years: []int32{2024},
	})

	assert.Equal(t, []string{"custom DESC"}, requests.base.SortCriteria)
	for _, request := range []export.GetIndicatorFilter{
		requests.contractDiff,
		requests.pair,
		requests.problematic,
		requests.dumping,
		requests.minimalDumping,
	} {
		assert.Empty(t, request.SortCriteria)
		assert.Equal(t, int32(3), request.Page)
		assert.Equal(t, int32(50), request.Limit)
		assert.Equal(t, []int32{2024}, request.Years)
	}
}
