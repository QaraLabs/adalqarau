package excel

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestSingleIndicatorStreamingWorkbookPreservesRowsStylesAndHyperlinks(t *testing.T) {
	reason := "проверка"
	source := func(_ context.Context, yield func([]analysis.ContractDiff) error) error {
		return yield([]analysis.ContractDiff{{ID: 7, FirstID: 11, LastID: 12, CustomerBIN: "001", SupplierBIN: "002", ContractCount: 2, Reason: &reason}})
	}
	reader, err := GenerateContractDiffBatchesExcelStream(t.Context(), source)
	require.NoError(t, err)
	defer reader.Close()
	workbook, err := excelize.OpenReader(reader)
	require.NoError(t, err)
	defer workbook.Close()

	require.Equal(t, []string{"Sheet1_1"}, workbook.GetSheetList())
	rows, err := workbook.GetRows("Sheet1_1")
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.Equal(t, "7", rows[1][0])
	require.Equal(t, "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/11", rows[1][2])
	link, target, err := workbook.GetCellHyperLink("Sheet1_1", "C2")
	require.NoError(t, err)
	require.True(t, link)
	require.Equal(t, rows[1][2], target)
	style, err := workbook.GetCellStyle("Sheet1_1", "F2")
	require.NoError(t, err)
	require.NotZero(t, style)
}

func TestSingleIndicatorStreamingWorkbookEnforcesExportQuota(t *testing.T) {
	budget, err := NewSpoolBudget(SpoolBudgetConfig{
		Directory: t.TempDir(), PerExportMaxBytes: 1024, GlobalMaxBytes: 1024,
		MinFreeBytes: 0, MaxConcurrent: 1,
	})
	require.NoError(t, err)
	ctx, release, err := budget.Begin(t.Context())
	require.NoError(t, err)
	defer func() { require.NoError(t, release()) }()
	source := func(_ context.Context, yield func([]analysis.CustomerSupplierPair) error) error {
		items := make([]analysis.CustomerSupplierPair, 200)
		for i := range items {
			items[i].ID = int64(i + 1)
			items[i].CustomerBIN = strings.Repeat("1", 64)
		}
		return yield(items)
	}
	reader, err := GenerateCustomerSupplierPairBatchesExcelStream(ctx, source)
	require.NoError(t, err)
	_, err = io.Copy(io.Discard, reader)
	require.ErrorContains(t, err, "per-export spool byte quota exceeded")
}

func TestConcurrentLargeSingleIndicatorExportsKeepPeakRSSBounded(t *testing.T) {
	if os.Getenv("LARGE_EXPORT_MEMORY_TEST") == "" {
		t.Skip("LARGE_EXPORT_MEMORY_TEST is not set")
	}
	before := processPeakRSSBytes(t)
	const exports = 2
	const rowsPerExport = 300000
	var wg sync.WaitGroup
	errs := make(chan error, exports)
	for exportIndex := range exports {
		wg.Add(1)
		go func(seed int) {
			defer wg.Done()
			source := generatedPairSource(rowsPerExport, seed)
			reader, err := GenerateCustomerSupplierPairBatchesExcelStream(context.Background(), source)
			if err == nil {
				_, err = io.Copy(io.Discard, reader)
			}
			errs <- err
		}(exportIndex)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	runtime.GC()
	after := processPeakRSSBytes(t)
	require.Less(t, after-before, int64(256<<20), "concurrent exports must not materialize all rows")
}

func TestSingleIndicatorWorkbookExcelRowBoundaryInteroperability(t *testing.T) {
	if os.Getenv("LARGE_EXPORT_BOUNDARY_TEST") == "" {
		t.Skip("LARGE_EXPORT_BOUNDARY_TEST is not set")
	}
	source := generatedPairSource(dataRowsPerSheet+1, 0)
	reader, err := GenerateCustomerSupplierPairBatchesExcelStream(t.Context(), source)
	require.NoError(t, err)
	workbook, err := excelize.OpenReader(reader)
	require.NoError(t, err)
	defer workbook.Close()
	require.Equal(t, []string{"Sheet1_1", "Sheet1_2"}, workbook.GetSheetList())
	value, err := workbook.GetCellValue("Sheet1_1", "A1048576")
	require.NoError(t, err)
	require.Equal(t, strconv.Itoa(dataRowsPerSheet), value)
	value, err = workbook.GetCellValue("Sheet1_2", "A2")
	require.NoError(t, err)
	require.Equal(t, strconv.Itoa(dataRowsPerSheet+1), value)
}

func generatedPairSource(total, seed int) BatchSource[analysis.CustomerSupplierPair] {
	return func(ctx context.Context, yield func([]analysis.CustomerSupplierPair) error) error {
		const batchSize = 4000
		for start := 0; start < total; start += batchSize {
			end := min(start+batchSize, total)
			batch := make([]analysis.CustomerSupplierPair, end-start)
			for i := range batch {
				id := seed*total + start + i + 1
				batch[i] = analysis.CustomerSupplierPair{ID: int64(id), CustomerBIN: fmt.Sprintf("%012d", id), SupplierBIN: fmt.Sprintf("%012d", id+1)}
			}
			if err := yield(batch); err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		return nil
	}
}

func processPeakRSSBytes(t *testing.T) int64 {
	t.Helper()
	file, err := os.Open("/proc/self/status")
	require.NoError(t, err)
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 3 && fields[0] == "VmHWM:" {
			kilobytes, parseErr := strconv.ParseInt(fields[1], 10, 64)
			require.NoError(t, parseErr)
			return kilobytes * 1024
		}
	}
	require.NoError(t, scanner.Err())
	t.Fatal("VmHWM was not found in /proc/self/status")
	return 0
}
