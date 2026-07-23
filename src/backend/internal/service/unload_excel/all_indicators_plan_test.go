package unloadexcel

import (
	"context"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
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
	assert.Equal(t, []int64{0, 4000, 8000}, cursors)
	assert.Equal(t, []int32{4000, 4000, 4000}, limits)
}

func TestStreamLimitedKeysetExportBatchesPreservesRequestedPageAndLimit(t *testing.T) {
	filter := export.GetIndicatorFilter{Offset: 4500, Limit: 25}
	fetch := func(_ context.Context, _ export.GetIndicatorFilter, afterID int64, limit int32) ([]int64, error) {
		if afterID >= 5000 {
			return nil, nil
		}
		count := min(int(limit), 5000-int(afterID))
		batch := make([]int64, count)
		for index := range batch {
			batch[index] = afterID + int64(index) + 1
		}
		return batch, nil
	}
	var got []int64
	err := streamLimitedKeysetExportBatches(t.Context(), filter, fetch, func(id int64) int64 { return id }, func(batch []int64) error {
		got = append(got, batch...)
		return nil
	})
	require.NoError(t, err)
	require.Len(t, got, 25)
	require.Equal(t, int64(4501), got[0])
	require.Equal(t, int64(4525), got[len(got)-1])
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
		Page: 3, Limit: 50, SortCriteria: []string{"custom DESC"}, Year: 2024,
	})

	assert.True(t, requests.base.Hidden)
	assert.Equal(t, []string{"custom DESC"}, requests.base.SortCriteria)
	for _, request := range []export.GetIndicatorFilter{
		requests.contractDiff,
		requests.pair,
		requests.problematic,
		requests.dumping,
		requests.minimalDumping,
	} {
		assert.True(t, request.Hidden)
		assert.Empty(t, request.SortCriteria)
		assert.Equal(t, int32(3), request.Page)
		assert.Equal(t, int32(50), request.Limit)
		assert.Equal(t, int32(2024), request.Year)
	}
}
