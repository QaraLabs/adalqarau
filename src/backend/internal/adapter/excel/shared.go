package excel

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/formatters"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/xuri/excelize/v2"
)

const (
	ColumnPadding      = 2
	MinColumnWidth     = 9
	StatusUndefinedStr = "Не определен"
)

// cellRef generates an Excel cell reference (e.g., "A1", "B2") more efficiently than fmt.Sprintf.
// This optimization is significant in hot paths like Excel generation with thousands of rows.
func cellRef(column string, row int) string {
	return column + strconv.Itoa(row)
}

func SetColumnWidths(ctx context.Context, f *excelize.File, sheet string, headers []string) {
	const op = "excel.SetColumnWidths"

	for colIndex, header := range headers {
		column, _ := excelize.ColumnNumberToName(colIndex + 1)
		width := float64(len(header) + ColumnPadding)
		width = max(width, MinColumnWidth)
		err := f.SetColWidth(sheet, column, column, width)
		if err != nil {
			logger.Info(ctx, "failed to set column width",
				slog.String("operation", op),
				slog.String("column", column),
				logger.WithError(err))
		}
	}
}

func CreatePipeAndWrite(ctx context.Context, f *excelize.File) (*io.PipeReader, error) {
	return createPipeAndWrite(ctx, f)
}

func createPipeAndWrite(ctx context.Context, f *excelize.File) (*io.PipeReader, error) {
	const op = "excel.CreatePipeAndWrite"

	reader, writer := io.Pipe()
	go func() {
		defer func() { _ = f.Close() }()
		if err := f.Write(&contextWriter{ctx: ctx, writer: writer}); err != nil {
			_ = writer.CloseWithError(fmt.Errorf("%s: failed to write excel data: %w", op, err))
			return
		}
		_ = writer.Close()
	}()
	return reader, nil
}

// StyleRange represents a range of cells and the style to apply to them.
type StyleRange struct {
	Start string
	End   string
	Style int
}

// ApplyCellStyles applies the given style ranges to the specified row in the Excel sheet.
func ApplyCellStyles(f *excelize.File, sheet string, styleRanges []StyleRange) error {
	const op = "excel.ApplyCellStyles"

	for _, sr := range styleRanges {
		if err := f.SetCellStyle(sheet, sr.Start, sr.End, sr.Style); err != nil {
			return fmt.Errorf("%s: failed to set cell style: %w", op, err)
		}
	}
	return nil
}

type excelStyles struct {
	textStyle     int
	numberStyle   int
	currencyStyle int
	floatStyle    int

	text     int
	number   int
	currency int
	float    int
}

type styleGroups struct {
	text     bool
	number   bool
	currency bool
	float    bool
}

func createSheetStylesByGroups(f *excelize.File, groups styleGroups) (*excelStyles, error) {
	styles := &excelStyles{}

	if groups.text {
		style, err := f.NewStyle(&excelize.Style{NumFmt: numFmtText})
		if err != nil {
			return nil, fmt.Errorf("failed to create text style: %w", err)
		}
		styles.textStyle = style
		styles.text = style
	}

	if groups.number {
		style, err := f.NewStyle(&excelize.Style{NumFmt: numFmtNumber})
		if err != nil {
			return nil, fmt.Errorf("failed to create number style: %w", err)
		}
		styles.numberStyle = style
		styles.number = style
	}

	if groups.currency {
		style, err := f.NewStyle(&excelize.Style{NumFmt: numFmtCurrency})
		if err != nil {
			return nil, fmt.Errorf("failed to create currency style: %w", err)
		}
		styles.currencyStyle = style
		styles.currency = style
	}

	if groups.float {
		style, err := f.NewStyle(&excelize.Style{NumFmt: numFmtFloat})
		if err != nil {
			return nil, fmt.Errorf("failed to create float style: %w", err)
		}
		styles.floatStyle = style
		styles.float = style
	}

	return styles, nil
}

func createOrRenameNamedSheet(f *excelize.File, sheetName string, isFirst bool) (string, error) {
	if isFirst {
		sheetIndex, sheetIndexErr := f.GetSheetIndex("Sheet1")
		if sheetIndexErr == nil && sheetIndex >= 0 {
			if setNameErr := f.SetSheetName("Sheet1", sheetName); setNameErr != nil {
				return "", fmt.Errorf("failed to rename Sheet1: %w", setNameErr)
			}
			return sheetName, nil
		}
	}

	if _, err := f.NewSheet(sheetName); err != nil {
		return "", fmt.Errorf("failed to create sheet %s: %w", sheetName, err)
	}

	return sheetName, nil
}

func createOrRenameIndexedSheet(
	f *excelize.File,
	baseSheet string,
	sheetIndex int,
) (string, error) {
	sheetName := fmt.Sprintf("%s_%d", baseSheet, sheetIndex+1)
	return createOrRenameNamedSheet(f, sheetName, sheetIndex == 0)
}

func createSheetHeaders(
	ctx context.Context,
	f *excelize.File,
	sheet string,
	headers []string,
) error {
	if err := f.SetSheetRow(sheet, "A1", &headers); err != nil {
		return fmt.Errorf("failed to set headers: %w", err)
	}

	SetColumnWidths(ctx, f, sheet, headers)
	return nil
}

func writeSheetRows[T any](
	f *excelize.File,
	sheet string,
	items []T,
	buildRow func(T) []any,
	applyStyles func(*excelize.File, string, int) error,
) error {
	for i, item := range items {
		rowIndex := i + headerRowOffset
		row := buildRow(item)

		cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}

		if applyStyles != nil {
			if err := applyStyles(f, sheet, rowIndex); err != nil {
				return err
			}
		}
	}

	return nil
}

// DumpingContractLike interface for contracts that share the same structure.
type DumpingContractLike interface {
	GetID() int64
	GetContractNumberSys() string
	GetDumpingPercentage() float64
	GetTotalPlannedSum() float64
	GetTotalContractSum() float64
	GetFaktTradeName() string
	GetCustomerBIN() string
	GetSupplierBIN() string
	GetRegionID() int
	GetYear() int
	GetStatus() int
	GetReason() string
	GetCreatedAt() string
	GetLastContractDate() *string
}

type genericDumpingContractStyles = excelStyles

func createDumpingContractStylesGeneric(f *excelize.File) (*genericDumpingContractStyles, error) {
	styles, err := createSheetStylesByGroups(
		f,
		styleGroups{
			text:     true,
			number:   true,
			currency: true,
			float:    true,
		},
	)
	if err != nil {
		return nil, err
	}

	return (*genericDumpingContractStyles)(styles), nil
}

func GenerateDumpingContractsExcelStreamGeneric[T DumpingContractLike](
	ctx context.Context,
	contracts []T,
	sheetPrefix string,
) (*io.PipeReader, error) {
	const op = "excel.GenerateDumpingContractsExcelStreamGeneric"

	f := newWorkbook(ctx)
	if err := createSheetDumpingContractsGeneric(
		ctx,
		f,
		"Sheet1",
		contracts,
		sheetPrefix,
	); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	reader, err := CreatePipeAndWrite(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
}

func createSheetDumpingContractsGeneric[T DumpingContractLike](
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	contracts []T,
	sheetPrefix string,
) error {
	const maxRowsPerSheet = 66530 // Excel hyperlink limit per sheet

	headers := []string{
		"ID", "Ссылка", "Номер договора", "Процент демпинга %", "Запланированная сумма",
		"Сумма договора", "Фактическое торговое наименование", "БИН Заказчика",
		"БИН Исполнителя", "Регион", "Год", "Статус", "Причина", "Дата создания",
		"Дата заключения последнего договора",
	}

	total := len(contracts)
	if total == 0 {
		return nil
	}

	numSheets := (total + maxRowsPerSheet - 1) / maxRowsPerSheet

	for sheetIndex := range numSheets {
		start := sheetIndex * maxRowsPerSheet
		end := min(start+maxRowsPerSheet, total)

		sheetName, err := createOrRenameIndexedSheet(f, sheetPrefix, sheetIndex)
		if err != nil {
			return err
		}

		if err = createSheetHeaders(ctx, f, sheetName, headers); err != nil {
			return err
		}

		styles, err := createDumpingContractStylesGeneric(f)
		if err != nil {
			return err
		}

		if err = writeSheetRows(
			f,
			sheetName,
			contracts[start:end],
			buildDumpingContractRowGeneric,
			func(f *excelize.File, sheet string, rowIndex int) error {
				return applyDumpingContractCellStylesGeneric(f, sheet, rowIndex, styles)
			},
		); err != nil {
			return err
		}
	}
	return nil
}

func buildDumpingContractRowGeneric[T DumpingContractLike](contract T) []any {
	reason := contract.GetReason()

	// Convert region ID to name
	regionName := region.FromInt32(int32(contract.GetRegionID())).String()

	// Convert status to text
	status := contract.GetStatus()
	var statusText string
	if status >= 0 && status <= 4 {
		statusText = common.IndicatorStatus(status).String()
	} else {
		statusText = StatusUndefinedStr
	}

	// Build contract URL
	contractURL := "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(
		contract.GetID(),
		10,
	)

	return []any{
		contract.GetID(),
		contractURL,
		contract.GetContractNumberSys(),
		fmt.Sprintf("%.2f", contract.GetDumpingPercentage()),
		contract.GetTotalPlannedSum(),
		contract.GetTotalContractSum(),
		contract.GetFaktTradeName(),
		contract.GetCustomerBIN(),
		contract.GetSupplierBIN(),
		regionName,
		contract.GetYear(),
		statusText,
		formatters.StringValueOrDash(&reason),
		contract.GetCreatedAt(),
		formatters.StringValueOrDash(contract.GetLastContractDate()),
	}
}

func applyDumpingContractCellStylesGeneric(
	f *excelize.File,
	sheet string,
	rowIndex int,
	styles *genericDumpingContractStyles,
) error {
	styleRanges := []StyleRange{
		{cellRef("A", rowIndex), cellRef("A", rowIndex), styles.textStyle},     // ID
		{cellRef("B", rowIndex), cellRef("B", rowIndex), styles.textStyle},     // Ссылка
		{cellRef("C", rowIndex), cellRef("C", rowIndex), styles.textStyle},     // Номер договора
		{cellRef("D", rowIndex), cellRef("D", rowIndex), styles.floatStyle},    // Процент демпинга
		{cellRef("E", rowIndex), cellRef("F", rowIndex), styles.currencyStyle}, // Суммы
		{
			cellRef("G", rowIndex),
			cellRef("G", rowIndex),
			styles.textStyle,
		}, // Фактическое торговое наименование
		{
			cellRef("H", rowIndex),
			cellRef("I", rowIndex),
			styles.textStyle,
		}, // БИН заказчика и поставщика
		{cellRef("J", rowIndex), cellRef("J", rowIndex), styles.textStyle},   // Регион (текст)
		{cellRef("K", rowIndex), cellRef("K", rowIndex), styles.numberStyle}, // Год
		{cellRef("L", rowIndex), cellRef("L", rowIndex), styles.textStyle},   // Статус (текст)
		{cellRef("M", rowIndex), cellRef("M", rowIndex), styles.textStyle},   // Причина
		{cellRef("N", rowIndex), cellRef("N", rowIndex), styles.textStyle},   // Дата создания
		{
			cellRef("O", rowIndex),
			cellRef("O", rowIndex),
			styles.textStyle,
		}, // Дата заключения последнего договора
	}

	return ApplyCellStyles(f, sheet, styleRanges)
}
