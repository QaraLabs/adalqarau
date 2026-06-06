package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	"github.com/xuri/excelize/v2"
)

func GenerateCustomerSupplierPairsExcelStream(
	ctx context.Context,
	pairs []analysis.CustomerSupplierPair,
) (*io.PipeReader, error) {
	const op = "excel.GenerateCustomerSupplierPairsExcelStream"

	f := excelize.NewFile()
	if err := createSheetCustomerSupplierPairs(ctx, f, "Sheet1", pairs); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	reader, err := CreatePipeAndWrite(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
}

// GenerateCustomerSupplierPairsMultiSheetExcelStream generates Excel with 2 sheets:
// - "За все время" (all-time data)
// - "По годам" (yearly data).
func GenerateCustomerSupplierPairsMultiSheetExcelStream(
	ctx context.Context,
	allTimePairs []analysis.CustomerSupplierPair,
	yearlyPairs []analysis.CustomerSupplierPair,
) (*io.PipeReader, error) {
	const op = "excel.GenerateCustomerSupplierPairsMultiSheetExcelStream"

	f := excelize.NewFile()

	// Create all-time sheet
	if err := createNamedSheetCustomerSupplierPairs(
		ctx,
		f,
		"За все время",
		allTimePairs,
		true,
	); err != nil {
		return nil, fmt.Errorf("%s: failed to create all-time sheet: %w", op, err)
	}

	// Create yearly sheet
	if err := createNamedSheetCustomerSupplierPairs(
		ctx,
		f,
		"По годам",
		yearlyPairs,
		false,
	); err != nil {
		return nil, fmt.Errorf("%s: failed to create yearly sheet: %w", op, err)
	}

	// Delete default Sheet1 if it exists
	_ = f.DeleteSheet("Sheet1")

	reader, err := CreatePipeAndWrite(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
}

func createNamedSheetCustomerSupplierPairs(
	ctx context.Context,
	f *excelize.File,
	sheetName string,
	pairs []analysis.CustomerSupplierPair,
	isFirst bool,
) error {
	const maxRowsPerSheet = 1048575 // Excel max rows - 1 for header

	headers := []string{
		"ID", "БИН Заказчика", "БИН Исполнителя", "Количество общих сделок",
		"Процент общих сделок у заказчика %", "Процент общих сделок у поставщика %",
		"Скрытые записи (менее 70% или менее 5 сделок)", "Год",
	}

	// Create the sheet
	if isFirst {
		// Rename Sheet1 if it's the first sheet
		if renameErr := f.SetSheetName("Sheet1", sheetName); renameErr != nil {
			// If Sheet1 doesn't exist, create new sheet
			if _, createErr := f.NewSheet(sheetName); createErr != nil {
				return fmt.Errorf("failed to create sheet %s: %w", sheetName, createErr)
			}
		}
	} else {
		if _, createErr := f.NewSheet(sheetName); createErr != nil {
			return fmt.Errorf("failed to create sheet %s: %w", sheetName, createErr)
		}
	}

	total := len(pairs)
	if total == 0 {
		// Write headers even for empty sheet
		if err := f.SetSheetRow(sheetName, "A1", &headers); err != nil {
			return fmt.Errorf("failed to set headers: %w", err)
		}
		SetColumnWidths(ctx, f, sheetName, headers)
		return nil
	}

	numSheets := (total + maxRowsPerSheet - 1) / maxRowsPerSheet

	for sheetIndex := range numSheets {
		start := sheetIndex * maxRowsPerSheet
		end := min(start+maxRowsPerSheet, total)

		currentSheetName := sheetName
		if sheetIndex > 0 {
			currentSheetName = fmt.Sprintf("%s_%d", sheetName, sheetIndex+1)
			if _, err := f.NewSheet(currentSheetName); err != nil {
				return fmt.Errorf("failed to create sheet: %w", err)
			}
		}

		if err := f.SetSheetRow(currentSheetName, "A1", &headers); err != nil {
			return fmt.Errorf("failed to set headers: %w", err)
		}

		styles, err := createCustomerSupplierPairStyles(f)
		if err != nil {
			return err
		}

		for i, pair := range pairs[start:end] {
			rowIndex := i + headerRowOffset
			row := buildCustomerSupplierPairRowWithYear(pair)
			cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
			if err = f.SetSheetRow(currentSheetName, cell, &row); err != nil {
				return err
			}

			if err = applyCustomerSupplierPairCellStylesWithYear(
				f,
				currentSheetName,
				rowIndex,
				styles,
			); err != nil {
				return err
			}
		}

		SetColumnWidths(ctx, f, currentSheetName, headers)
	}
	return nil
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

			if err = applyCustomerSupplierPairCellStyles(
				f,
				sheetName,
				rowIndex,
				styles,
			); err != nil {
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

func buildCustomerSupplierPairRowWithYear(pair analysis.CustomerSupplierPair) []interface{} {
	return []interface{}{
		pair.ID,
		pair.CustomerBIN,
		pair.SupplierBIN,
		pair.Count,
		fmt.Sprintf("%.2f", pair.CustomerPercentage),
		fmt.Sprintf("%.2f", pair.SupplierPercentage),
		pair.Hidden,
		pair.Year,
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

func applyCustomerSupplierPairCellStylesWithYear(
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
		{fmt.Sprintf("H%d", rowIndex), fmt.Sprintf("H%d", rowIndex), styles.numberStyle},
	}

	return ApplyCellStyles(f, sheet, styleRanges)
}
