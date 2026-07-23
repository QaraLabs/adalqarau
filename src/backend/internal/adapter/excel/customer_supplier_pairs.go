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

	f := newWorkbook(ctx)
	if err := createSheetCustomerSupplierPairs(ctx, f, "Sheet1", pairs); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	reader, err := createPipeAndWrite(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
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
