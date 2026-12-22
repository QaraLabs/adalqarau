package excel

import (
	"bufio"
	"bytes"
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
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	"github.com/stretchr/testify/require"
)

func TestSingleIndicatorStreamingWorkbookPreservesRowsStylesAndHyperlinks(t *testing.T) {
	source := func(_ context.Context, yield func([]analysis.ContractDiff) error) error {
		return yield([]analysis.ContractDiff{{ID: 7, FirstID: 11, LastID: 12, CustomerBIN: "001", SupplierBIN: "002", ContractCount: 2}})
	}
	reader, err := GenerateContractDiffBatchesExcelStream(t.Context(), source)
	require.NoError(t, err)
	defer reader.Close()
	workbook := openTestXLSX(t, reader)

	require.Equal(t, []string{"Sheet1_1"}, workbook.sheetList())
	rows, err := workbook.rows("Sheet1_1")
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.Equal(t, "7", rows[1][0])
	require.Equal(t, "https://old.goszakup.gov.kz/ru/egzcontract/cpublic/show/11", rows[1][2])
	link, target, err := workbook.hyperlink("Sheet1_1", "C2")
	require.NoError(t, err)
	require.True(t, link)
	require.Equal(t, rows[1][2], target)
	style, err := workbook.cellStyle("Sheet1_1", "F2")
	require.NoError(t, err)
	require.NotZero(t, style)
}

// Excel opens a worksheet with more than 65,530 hyperlinks as a damaged file.
func TestLinkedWorkbooksStayWithinTheHyperlinkLimitOfASheet(t *testing.T) {
	const excelHyperlinkLimit = 65530
	const rowCount = excelHyperlinkLimit + 1

	reader, err := GenerateDumpingContractBatchesExcelStream(t.Context(),
		func(_ context.Context, yield func([]analysis.DumpingContract) error) error {
			return yield(make([]analysis.DumpingContract, rowCount))
		})
	require.NoError(t, err)
	defer reader.Close()
	workbook := openTestXLSX(t, reader)

	links := 0
	for _, name := range workbook.sheetList() {
		// Counting in the raw part spares parsing every cell of 65,531 rows.
		sheetLinks := bytes.Count(workbook.files[workbook.sheetPath(name)], []byte("<hyperlink "))
		require.LessOrEqual(t, sheetLinks, excelHyperlinkLimit, "sheet %s", name)
		links += sheetLinks
	}
	require.Equal(t, rowCount, links)
}

// The workbook goes to object storage as it is written, so it takes no spool.
func TestSingleIndicatorWorkbookIsNotChargedToTheSpoolQuota(t *testing.T) {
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
	written, err := io.Copy(io.Discard, reader)
	require.NoError(t, err)
	require.Greater(t, written, int64(1024))
}

// A reader of the workbook repeats the decision from one row: the compared
// price is at or above the boundary, which follows from the quartiles.
func TestAnomalousPriceWorkbookShowsTheGroupAndTheBoundary(t *testing.T) {
	source := func(_ context.Context, yield func([]export.AnomalousPrice) error) error {
		return yield([]export.AnomalousPrice{{
			ID: 1, ContractID: 2, RefEnstruCode: "code", RefUnitsCode: "839", ActualPrice: 64_000,
			ComparedPrice: new(3200.0), ComparedUnitCode: "796",
			EnstruMedianPrice: new(4000.0), EnstruDeviationPct: new(-20.0),
			GoszakupMedianPrice: new(200.0), GoszakupDeviationPct: new(1500.0),
			GoszakupLowerQuartile: new(100.0), GoszakupUpperQuartile: new(400.0),
			GoszakupBoundaryPrice: new(3199.99), GoszakupGroupSize: new(int64(30)), Year: 2025,
		}})
	}
	reader, err := GenerateAnomalousPriceBatchesExcelStream(t.Context(), source)
	require.NoError(t, err)
	defer reader.Close()
	workbook := openTestXLSX(t, reader)
	rows, err := workbook.rows(workbook.sheetList()[0])
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.Len(t, rows[1], len(rows[0]))

	row := make(map[string]string, len(rows[0]))
	for i, header := range rows[0] {
		row[header] = rows[1][i]
	}
	for header, want := range map[string]string{
		"Медиана ЕНС-ТРУ": "4000.00", "Отклонение ЕНС-ТРУ %": "-20.00",
		"Медиана Госзакуп": "200.00", "Отклонение Госзакуп %": "1500.00",
		"Сравниваемая цена": "3200.00", "Ед. изм. сравнения": "796",
		"Нижний квартиль Госзакуп (Q1)": "100.00", "Верхний квартиль Госзакуп (Q3)": "400.00",
		"Граница сигнала": "3199.99", "Количество цен в группе": "30",
	} {
		require.Equal(t, want, row[header], header)
	}
}

func TestOptionalCellsShowTheirValueNotAnAddress(t *testing.T) {
	name, price := "Бумага", 12.5
	var missing *string
	var cells strings.Builder
	require.NoError(t, writeXLSXCell(&cells, "A1", xlsxStyleText, &name))
	require.NoError(t, writeXLSXCell(&cells, "B1", xlsxStyleFloat, &price))
	require.NoError(t, writeXLSXCell(&cells, "C1", xlsxStyleText, missing))
	require.Equal(t,
		`<c r="A1" s="1" t="inlineStr"><is><t xml:space="preserve">Бумага</t></is></c>`+
			`<c r="B1" s="4"><v>12.5</v></c><c r="C1" s="1"/>`,
		cells.String())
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
	workbook := openTestXLSX(t, reader)
	require.Equal(t, []string{"Sheet1_1", "Sheet1_2"}, workbook.sheetList())
	value, err := workbook.cellValue("Sheet1_1", "A1048576")
	require.NoError(t, err)
	require.Equal(t, strconv.Itoa(dataRowsPerSheet), value)
	value, err = workbook.cellValue("Sheet1_2", "A2")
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

// The number of an unscored contract is a placeholder, not a score of zero.
func TestSuspiciousContractWorkbookShowsAMissingScoreAsMissing(t *testing.T) {
	reader, err := GenerateSuspiciousContractBatchesExcelStream(t.Context(),
		func(_ context.Context, yield func([]suspiciouscontracts.Contract) error) error {
			return yield([]suspiciouscontracts.Contract{
				{ContractID: 1, Score: 0, RiskLevel: "low"},
				{ContractID: 2, Score: 0, RiskLevel: "unknown"},
			})
		})
	require.NoError(t, err)
	defer reader.Close()
	workbook := openTestXLSX(t, reader)
	rows, err := workbook.rows(workbook.sheetList()[0])
	require.NoError(t, err)
	require.Len(t, rows, 3)
	require.Equal(t, []string{"Балл риска", "Уровень риска"}, rows[0][6:8])
	require.Equal(t, []string{"0", "Низкий"}, rows[1][6:8])
	require.Equal(t, []string{"-", "Недостаточно данных"}, rows[2][6:8])
}
