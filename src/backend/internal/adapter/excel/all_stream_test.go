package excel

import (
	"bytes"
	"context"
	"io"
	"os"
	"runtime"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func emptySource[T any](context.Context, func([]T) error) error { return nil }

func allIndicatorsSourcesForTest() AllIndicatorsSources {
	return AllIndicatorsSources{
		ContractDiffs:           emptySource[analysis.ContractDiff],
		CustomerSupplierPairs:   emptySource[analysis.CustomerSupplierPair],
		ProblematicContracts:    emptySource[analysis.ProblematicContract],
		DumpingContracts:        emptySource[analysis.DumpingContract],
		MinimalDumpingContracts: emptySource[analysis.MinimalDumpingContract],
		Contracts:               emptySource[contract.Contract],
		ContractPayments:        emptySource[contract.Payment],
	}
}

func TestAllIndicatorsWorkbookStreamsCompleteOrderedBatches(t *testing.T) {
	t.Parallel()

	sources := allIndicatorsSourcesForTest()
	batches := [][]contract.Contract{
		{{ID: 1}, {ID: 2}},
		{{ID: 3}, {ID: 4}},
		{{ID: 5}},
	}
	maxBatch := 0
	sources.Contracts = func(_ context.Context, yield func([]contract.Contract) error) error {
		for _, batch := range batches {
			maxBatch = max(maxBatch, len(batch))
			if err := yield(batch); err != nil {
				return err
			}
		}
		return nil
	}
	sources.ContractPayments = func(_ context.Context, yield func([]contract.Payment) error) error {
		return yield([]contract.Payment{
			{ContractID: 1, PayDate: "2024-01-01", PaySum: 10},
			{ContractID: 5, PayDate: "2024-01-02", PaySum: 20},
		})
	}

	reader, err := GenerateAllIndicatorsExcelStream(t.Context(), sources)
	require.NoError(t, err)
	workbook, err := excelize.OpenReader(reader)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, workbook.Close()) })

	rows, err := workbook.GetRows(sheetContracts + "_1")
	require.NoError(t, err)
	require.Len(t, rows, 6)
	for i := 1; i <= 5; i++ {
		assert.Equal(t, strconv.Itoa(i), rows[i][0])
	}
	paymentRows, err := workbook.GetRows(sheetPaymentsBase + "_1")
	require.NoError(t, err)
	require.Len(t, paymentRows, 3)
	assert.Equal(t, []string{"1", "2024-01-01"}, paymentRows[1][:2])
	assert.Contains(t, paymentRows[1][2], "10.00")
	assert.Equal(t, []string{"5", "2024-01-02"}, paymentRows[2][:2])
	assert.Contains(t, paymentRows[2][2], "20.00")
	assert.Equal(t, 2, maxBatch)
}

func TestAllIndicatorsWorkbookPreservesStylesAndHyperlinks(t *testing.T) {
	t.Parallel()

	amount := 1250.5
	percent := 10.25
	sources := allIndicatorsSourcesForTest()
	sources.ContractDiffs = func(_ context.Context, yield func([]analysis.ContractDiff) error) error {
		return yield([]analysis.ContractDiff{{
			ID: 1, FirstID: 11, LastID: 12, FirstContractSum: &amount,
			LastContractSum: &amount, ContractSumDiffPercent: &percent, ContractCount: 2,
		}})
	}
	reader, err := GenerateAllIndicatorsExcelStream(t.Context(), sources)
	require.NoError(t, err)
	workbook, err := excelize.OpenReader(reader)
	require.NoError(t, err)
	defer func() { require.NoError(t, workbook.Close()) }()

	linked, target, err := workbook.GetCellHyperLink(sheetContractDiff+"_1", "C2")
	require.NoError(t, err)
	require.True(t, linked)
	require.Contains(t, target, "/11")
	textStyle, err := workbook.GetCellStyle(sheetContractDiff+"_1", "C2")
	require.NoError(t, err)
	currencyStyle, err := workbook.GetCellStyle(sheetContractDiff+"_1", "F2")
	require.NoError(t, err)
	numberStyle, err := workbook.GetCellStyle(sheetContractDiff+"_1", "K2")
	require.NoError(t, err)
	require.NotZero(t, textStyle)
	require.NotEqual(t, textStyle, currencyStyle)
	require.NotEqual(t, currencyStyle, numberStyle)
}

func TestStreamSheetSplitsAtExcelRowLimitWithoutMissingOrDuplicateRows(t *testing.T) {
	t.Parallel()

	items := []contract.Payment{
		{ContractID: 1}, {ContractID: 2}, {ContractID: 3},
		{ContractID: 4}, {ContractID: 5},
	}
	var data bytes.Buffer
	streaming := newStreamingXLSX(t.Context(), &data)
	err := writeSheetSeries(
		t.Context(),
		streaming,
		"Rows",
		2,
		[]string{"ID"},
		func(_ context.Context, yield func([]contract.Payment) error) error {
			return yield(items)
		},
		func(item contract.Payment) []any { return []any{item.ContractID} },
		[]xlsxCellStyle{xlsxStyleText},
		nil,
	)
	require.NoError(t, err)
	require.NoError(t, streaming.Close())
	workbook, err := excelize.OpenReader(bytes.NewReader(data.Bytes()))
	require.NoError(t, err)
	defer func() { require.NoError(t, workbook.Close()) }()

	var ids []string
	for _, sheet := range []string{"Rows_1", "Rows_2", "Rows_3"} {
		rows, rowsErr := workbook.GetRows(sheet)
		require.NoError(t, rowsErr)
		for _, row := range rows[1:] {
			ids = append(ids, row[0])
		}
	}
	assert.Equal(t, []string{"1", "2", "3", "4", "5"}, ids)
}

func TestAllIndicatorsWorkbookProductionSizedInputKeepsHeapAndTempFilesBounded(t *testing.T) {
	if os.Getenv("ALL_INDICATORS_MEMORY_TEST") == "" {
		t.Skip("ALL_INDICATORS_MEMORY_TEST is not set")
	}

	const totalRows = 250000
	tempDir := t.TempDir()
	t.Setenv("TMPDIR", tempDir)
	sources := allIndicatorsSourcesForTest()
	sources.Contracts = func(_ context.Context, yield func([]contract.Contract) error) error {
		for start := 0; start < totalRows; start += 4000 {
			end := min(start+4000, totalRows)
			batch := make([]contract.Contract, end-start)
			for index := range batch {
				batch[index].ID = int64(start + index + 1)
			}
			if err := yield(batch); err != nil {
				return err
			}
		}
		return nil
	}
	streamingSources := sources
	budget := testSpoolBudget(t, SpoolBudgetConfig{
		Directory: t.TempDir(), PerExportMaxBytes: 512 << 20, GlobalMaxBytes: 512 << 20, MaxConcurrent: 1,
	})
	sources = AllIndicatorsSources{
		SpoolBudget: budget,
		Open: func(context.Context) (AllIndicatorsSources, func() error, error) {
			return streamingSources, func() error { return nil }, nil
		},
	}

	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	var peak atomic.Uint64
	peak.Store(before.HeapAlloc)
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(5 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				var stats runtime.MemStats
				runtime.ReadMemStats(&stats)
				for current := peak.Load(); stats.HeapAlloc > current && !peak.CompareAndSwap(current, stats.HeapAlloc); current = peak.Load() {
				}
			case <-stop:
				return
			}
		}
	}()

	reader, err := GenerateAllIndicatorsExcelStream(t.Context(), sources)
	require.NoError(t, err)
	_, err = io.Copy(io.Discard, reader)
	require.NoError(t, err)
	close(stop)
	<-done
	assert.Less(t, peak.Load()-before.HeapAlloc, uint64(512<<20))
	entries, err := os.ReadDir(tempDir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestAllIndicatorsWorkbookStopsOnCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	sources := allIndicatorsSourcesForTest()
	sources.ContractDiffs = func(_ context.Context, yield func([]analysis.ContractDiff) error) error {
		cancel()
		return yield([]analysis.ContractDiff{{ID: 1}})
	}

	reader, err := GenerateAllIndicatorsExcelStream(ctx, sources)
	require.NoError(t, err)
	_, err = io.ReadAll(reader)
	require.ErrorIs(t, err, context.Canceled)
}
