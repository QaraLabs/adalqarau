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

	currentSheetName, err := createOrRenameNamedSheet(f, sheetName, isFirst)
	if err != nil {
		return fmt.Errorf("failed to create sheet %s: %w", sheetName, err)
	}

	total := len(pairs)
	if total == 0 {
		// Write headers even for empty sheet
		if err = createSheetHeaders(ctx, f, currentSheetName, headers); err != nil {
			return err
		}
		return nil
	}

	numSheets := (total + maxRowsPerSheet - 1) / maxRowsPerSheet
	var styles *customerSupplierPairStyles

	for sheetIndex := range numSheets {
		start := sheetIndex * maxRowsPerSheet
		end := min(start+maxRowsPerSheet, total)

		if sheetIndex > 0 {
			currentSheetName, err = createOrRenameNamedSheet(
				f,
				fmt.Sprintf("%s_%d", sheetName, sheetIndex+1),
				false,
			)
			if err != nil {
				return err
			}
		}

		if err = createSheetHeaders(ctx, f, currentSheetName, headers); err != nil {
			return err
		}

		styles, err = createCustomerSupplierPairStyles(f)
		if err != nil {
			return err
		}

		if err = writeSheetRows(
			f,
			currentSheetName,
			pairs[start:end],
			buildCustomerSupplierPairRowWithYear,
			func(f *excelize.File, sheet string, rowIndex int) error {
				return applyCustomerSupplierPairCellStylesWithYear(f, sheet, rowIndex, styles)
			},
		); err != nil {
			return err
		}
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

		sheetName, err := createOrRenameIndexedSheet(f, baseSheet, sheetIndex)
		if err != nil {
			return err
		}

		if err = createSheetHeaders(ctx, f, sheetName, headers); err != nil {
			return err
		}

		styles, err := createCustomerSupplierPairStyles(f)
		if err != nil {
			return err
		}

		if err = writeSheetRows(
			f,
			sheetName,
			pairs[start:end],
			buildCustomerSupplierPairRow,
			func(f *excelize.File, sheet string, rowIndex int) error {
				return applyCustomerSupplierPairCellStyles(f, sheet, rowIndex, styles)
			},
		); err != nil {
			return err
		}
	}
	return nil
}

type customerSupplierPairStyles struct {
	textStyle   int
	numberStyle int
	floatStyle  int
}

func createCustomerSupplierPairStyles(f *excelize.File) (*customerSupplierPairStyles, error) {
	styles, err := createSheetStylesByGroups(
		f,
		styleGroups{
			text:   true,
			number: true,
			float:  true,
		},
	)
	if err != nil {
		return nil, err
	}

	return &customerSupplierPairStyles{
		textStyle:   styles.textStyle,
		numberStyle: styles.numberStyle,
		floatStyle:  styles.floatStyle,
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
