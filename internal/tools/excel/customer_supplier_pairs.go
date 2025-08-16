package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/model/analysis"

	excelize "github.com/xuri/excelize/v2"
)

func GenerateCustomerSupplierPairsExcelStream(
	ctx context.Context,
	pairs []analysis.CustomerSupplierPair,
) (*io.PipeReader, error) {
	f := excelize.NewFile()
	if err := createSheetCustomerSupplierPairs(ctx, f, "Sheet1", pairs); err != nil {
		return nil, err
	}
	return CreatePipeAndWrite(f)
}

func createSheetCustomerSupplierPairs(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	pairs []analysis.CustomerSupplierPair,
) error {
	const maxRowsPerSheet = 1048575 // Excel max rows - 1 for header

	headers := []string{
		"ID", "БИН Заказчика", "БИН Исполнителя", "Количество общих сделок",
		"Процент общих сделок у заказчика %", "Процент общих сделок у поставщика %",
		"Скрытые записи (менее 70% или менее 5 сделок)",
	}

	total := len(pairs)
	if total == 0 {
		return nil
	}

	numSheets := (total + maxRowsPerSheet - 1) / maxRowsPerSheet

	for sheetIndex := range numSheets {
		start := sheetIndex * maxRowsPerSheet
		end := min(start+maxRowsPerSheet, total)

		sheetName, err := createOrRenameCustomerSupplierSheet(f, baseSheet, sheetIndex)
		if err != nil {
			return err
		}

		if err = f.SetSheetRow(sheetName, "A1", &headers); err != nil {
			return fmt.Errorf("failed to set headers: %w", err)
		}

		styles, err := createCustomerSupplierPairStyles(f)
		if err != nil {
			return err
		}

		for i, pair := range pairs[start:end] {
			rowIndex := i + headerRowOffset
			row := buildCustomerSupplierPairRow(pair)
			cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
			if err = f.SetSheetRow(sheetName, cell, &row); err != nil {
				return err
			}

			if err = applyCustomerSupplierPairCellStyles(f, sheetName, rowIndex, styles); err != nil {
				return err
			}
		}

		SetColumnWidths(ctx, f, sheetName, headers)
	}
	return nil
}

func createOrRenameCustomerSupplierSheet(
	f *excelize.File,
	baseSheet string,
	sheetIndex int,
) (string, error) {
	sheetName := fmt.Sprintf("%s_%d", baseSheet, sheetIndex+1)

	if sheetIndex == 0 {
		err := f.SetSheetName("Sheet1", sheetName)
		if err != nil {
			return "", fmt.Errorf("failed to rename Sheet1: %w", err)
		}
	} else {
		if _, err := f.NewSheet(sheetName); err != nil {
			return "", fmt.Errorf("failed to create sheet: %w", err)
		}
	}

	return sheetName, nil
}

type customerSupplierPairStyles struct {
	textStyle   int
	numberStyle int
	floatStyle  int
}

func createCustomerSupplierPairStyles(f *excelize.File) (*customerSupplierPairStyles, error) {
	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtText})
	if err != nil {
		return nil, fmt.Errorf("failed to create text style: %w", err)
	}
	numberStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtNumber})
	if err != nil {
		return nil, fmt.Errorf("failed to create number style: %w", err)
	}
	floatStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtFloat})
	if err != nil {
		return nil, fmt.Errorf("failed to create float style: %w", err)
	}

	return &customerSupplierPairStyles{
		textStyle:   textStyle,
		numberStyle: numberStyle,
		floatStyle:  floatStyle,
	}, nil
}

func buildCustomerSupplierPairRow(pair analysis.CustomerSupplierPair) []interface{} {
	return []interface{}{
		pair.ID,
		pair.CustomerBIN,
		pair.SupplierBIN,
		pair.Count,
		fmt.Sprintf("%.2f", pair.CustomerPercentage),
		fmt.Sprintf("%.2f", pair.SupplierPercentage),
		pair.Hidden,
	}
}

func applyCustomerSupplierPairCellStyles(
	f *excelize.File,
	sheet string,
	rowIndex int,
	styles *customerSupplierPairStyles,
) error {
	styleRanges := []StyleRange{
		{fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("A%d", rowIndex), styles.textStyle},
		{fmt.Sprintf("B%d", rowIndex), fmt.Sprintf("B%d", rowIndex), styles.textStyle},
		{fmt.Sprintf("C%d", rowIndex), fmt.Sprintf("C%d", rowIndex), styles.textStyle},
		{fmt.Sprintf("D%d", rowIndex), fmt.Sprintf("D%d", rowIndex), styles.numberStyle},
		{fmt.Sprintf("E%d", rowIndex), fmt.Sprintf("E%d", rowIndex), styles.floatStyle},
		{fmt.Sprintf("F%d", rowIndex), fmt.Sprintf("F%d", rowIndex), styles.floatStyle},
		{fmt.Sprintf("G%d", rowIndex), fmt.Sprintf("G%d", rowIndex), styles.textStyle},
	}

	return ApplyCellStyles(f, sheet, styleRanges)
}
