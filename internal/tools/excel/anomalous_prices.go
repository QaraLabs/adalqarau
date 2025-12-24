package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/region"
	anomalous_prices "github.com/DACA-Project/daca-api/internal/repository/anomalous_prices"
	"github.com/xuri/excelize/v2"
)

func GenerateAnomalousPricesExcelStream(
	ctx context.Context,
	prices []anomalous_prices.AnomalousPrice,
) (*io.PipeReader, error) {
	f := excelize.NewFile()
	if err := createSheetAnomalousPrices(ctx, f, "Sheet1", prices); err != nil {
		return nil, err
	}
	return CreatePipeAndWrite(f)
}

func createSheetAnomalousPrices(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	prices []anomalous_prices.AnomalousPrice,
) error {
	const maxRowsPerSheet = 1048575 // Excel max rows - 1 for header

	headers := []string{
		"ID", "ID Договора", "ID Плана договора", "Код ЕНСТРУ", "Код единицы измерения",
		"Фактическая цена", "Медианная цена", "Отклонение %",
		"БИН Заказчика", "БИН Поставщика", "Регион", "Год", "Статус", "Причина",
	}

	total := len(prices)
	if total == 0 {
		return nil
	}

	numSheets := (total + maxRowsPerSheet - 1) / maxRowsPerSheet

	for sheetIndex := range numSheets {
		start := sheetIndex * maxRowsPerSheet
		end := min(start+maxRowsPerSheet, total)

		sheetName, err := createOrRenameAnomalousPricesSheet(f, baseSheet, sheetIndex)
		if err != nil {
			return err
		}

		if err = f.SetSheetRow(sheetName, "A1", &headers); err != nil {
			return fmt.Errorf("failed to set headers: %w", err)
		}

		styles, err := createAnomalousPricesStyles(f)
		if err != nil {
			return err
		}

		for i, price := range prices[start:end] {
			rowIndex := i + headerRowOffset
			row := buildAnomalousPriceRow(price)
			cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
			if err = f.SetSheetRow(sheetName, cell, &row); err != nil {
				return err
			}

			if err = applyAnomalousPriceCellStyles(f, sheetName, rowIndex, styles); err != nil {
				return err
			}
		}

		SetColumnWidths(ctx, f, sheetName, headers)
	}
	return nil
}

func createOrRenameAnomalousPricesSheet(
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

type anomalousPricesStyles struct {
	textStyle     int
	numberStyle   int
	currencyStyle int
	floatStyle    int
}

func createAnomalousPricesStyles(f *excelize.File) (*anomalousPricesStyles, error) {
	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtText})
	if err != nil {
		return nil, fmt.Errorf("failed to create text style: %w", err)
	}
	numberStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtNumber})
	if err != nil {
		return nil, fmt.Errorf("failed to create number style: %w", err)
	}
	currencyStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtCurrency})
	if err != nil {
		return nil, fmt.Errorf("failed to create currency style: %w", err)
	}
	floatStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtFloat})
	if err != nil {
		return nil, fmt.Errorf("failed to create float style: %w", err)
	}

	return &anomalousPricesStyles{
		textStyle:     textStyle,
		numberStyle:   numberStyle,
		currencyStyle: currencyStyle,
		floatStyle:    floatStyle,
	}, nil
}

func buildAnomalousPriceRow(price anomalous_prices.AnomalousPrice) []interface{} {
	reason := ""
	if price.Reason != nil {
		reason = *price.Reason
	}

	// Convert region ID to name
	regionName := region.FromInt32(int32(price.RegionID)).String()

	// Convert status to text
	var statusText string
	if price.Status >= 0 && price.Status <= 4 {
		statusText = common.IndicatorStatus(price.Status).String()
	} else {
		statusText = StatusUndefinedStr
	}

	return []interface{}{
		price.ID,
		price.ContractID,
		price.ContractPlanID,
		price.RefEnstruCode,
		price.RefUnitsCode,
		price.ActualPrice,
		price.MedianPrice,
		fmt.Sprintf("%.2f", price.DeviationPercentage),
		price.CustomerBin,
		price.SupplierBin,
		regionName,
		price.Year,
		statusText,
		reason,
	}
}

func applyAnomalousPriceCellStyles(
	f *excelize.File,
	sheet string,
	rowIndex int,
	styles *anomalousPricesStyles,
) error {
	styleRanges := []StyleRange{
		{cellRef("A", rowIndex), cellRef("A", rowIndex), styles.numberStyle},   // ID
		{cellRef("B", rowIndex), cellRef("B", rowIndex), styles.numberStyle},   // Contract ID
		{cellRef("C", rowIndex), cellRef("C", rowIndex), styles.numberStyle},   // Contract Plan ID
		{cellRef("D", rowIndex), cellRef("D", rowIndex), styles.textStyle},     // Ref Enstru Code
		{cellRef("E", rowIndex), cellRef("E", rowIndex), styles.textStyle},     // Ref Units Code
		{cellRef("F", rowIndex), cellRef("F", rowIndex), styles.currencyStyle}, // Actual Price
		{cellRef("G", rowIndex), cellRef("G", rowIndex), styles.currencyStyle}, // Median Price
		{cellRef("H", rowIndex), cellRef("H", rowIndex), styles.floatStyle},    // Deviation %
		{cellRef("I", rowIndex), cellRef("I", rowIndex), styles.textStyle},     // Customer BIN
		{cellRef("J", rowIndex), cellRef("J", rowIndex), styles.textStyle},     // Supplier BIN
		{cellRef("K", rowIndex), cellRef("K", rowIndex), styles.textStyle},     // Region
		{cellRef("L", rowIndex), cellRef("L", rowIndex), styles.numberStyle},   // Year
		{cellRef("M", rowIndex), cellRef("M", rowIndex), styles.textStyle},     // Status
		{cellRef("N", rowIndex), cellRef("N", rowIndex), styles.textStyle},     // Reason
	}

	return ApplyCellStyles(f, sheet, styleRanges)
}
