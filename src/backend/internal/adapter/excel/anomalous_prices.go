package excel

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/xuri/excelize/v2"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/anomalous_prices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/formatters"
)

func GenerateAnomalousPricesExcelStream(
	ctx context.Context,
	prices []anomalous_prices.AnomalousPrice,
) (*io.PipeReader, error) {
	const op = "excel.GenerateAnomalousPricesExcelStream"

	f := excelize.NewFile()
	if err := createSheetAnomalousPrices(ctx, f, "Sheet1", prices); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	reader, err := CreatePipeAndWrite(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
}

func createSheetAnomalousPrices(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	prices []anomalous_prices.AnomalousPrice,
) error {
	const maxRowsPerSheet = 65000 // Excel hyperlink limit per sheet (~65,530)

	headers := []string{
		"ID", "ID Договора", "Ссылка", "Код ТРУ", "Наименование ТРУ", "Ед. изм.",
		"Цена договора", "Медиана ЕНС-ТРУ", "Отклонение ЕНС-ТРУ %",
		"Медиана Госзакуп", "Отклонение Госзакуп %",
		"БИН Заказчика", "БИН Исполнителя", "Регион", "Год", "Статус", "Причина",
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

func buildAnomalousPriceRow(price anomalous_prices.AnomalousPrice) []any {
	reason := ""
	if price.Reason != nil {
		reason = *price.Reason
	}

	refEnstruName := ""
	if price.RefEnstruName != nil {
		refEnstruName = *price.RefEnstruName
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

	// Format optional float values
	enstruMedian := formatters.FloatValueOrDash(price.EnstruMedianPrice)
	enstruDeviation := formatters.FloatValueOrDash(price.EnstruDeviationPct)
	goszakupMedian := formatters.FloatValueOrDash(price.GoszakupMedianPrice)
	goszakupDeviation := formatters.FloatValueOrDash(price.GoszakupDeviationPct)

	// Build contract URL
	contractURL := "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(
		price.ContractID,
		10,
	)

	return []any{
		price.ID,
		price.ContractID,
		contractURL,
		price.RefEnstruCode,
		refEnstruName,
		price.RefUnitsCode,
		price.ActualPrice,
		enstruMedian,
		enstruDeviation,
		goszakupMedian,
		goszakupDeviation,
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
		{cellRef("C", rowIndex), cellRef("C", rowIndex), styles.textStyle},     // Ссылка
		{cellRef("D", rowIndex), cellRef("D", rowIndex), styles.textStyle},     // Код ТРУ
		{cellRef("E", rowIndex), cellRef("E", rowIndex), styles.textStyle},     // Наименование ТРУ
		{cellRef("F", rowIndex), cellRef("F", rowIndex), styles.textStyle},     // Ед. изм.
		{cellRef("G", rowIndex), cellRef("G", rowIndex), styles.currencyStyle}, // Цена договора
		{cellRef("H", rowIndex), cellRef("H", rowIndex), styles.currencyStyle}, // Медиана ЕНС-ТРУ
		{
			cellRef("I", rowIndex),
			cellRef("I", rowIndex),
			styles.floatStyle,
		}, // Отклонение ЕНС-ТРУ %
		{cellRef("J", rowIndex), cellRef("J", rowIndex), styles.currencyStyle}, // Медиана Госзакуп
		{
			cellRef("K", rowIndex),
			cellRef("K", rowIndex),
			styles.floatStyle,
		}, // Отклонение Госзакуп %
		{cellRef("L", rowIndex), cellRef("L", rowIndex), styles.textStyle},   // БИН Заказчика
		{cellRef("M", rowIndex), cellRef("M", rowIndex), styles.textStyle},   // БИН Исполнителя
		{cellRef("N", rowIndex), cellRef("N", rowIndex), styles.textStyle},   // Регион
		{cellRef("O", rowIndex), cellRef("O", rowIndex), styles.numberStyle}, // Год
		{cellRef("P", rowIndex), cellRef("P", rowIndex), styles.textStyle},   // Статус
		{cellRef("Q", rowIndex), cellRef("Q", rowIndex), styles.textStyle},   // Причина
	}

	return ApplyCellStyles(f, sheet, styleRanges)
}
