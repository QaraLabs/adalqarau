package excel

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/xuri/excelize/v2"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/formatters"
)

func GenerateContractFragmentationExcelStream(
	ctx context.Context,
	items []analysis.ContractFragmentation,
) (*io.PipeReader, error) {
	const op = "excel.GenerateContractFragmentationExcelStream"

	f := newWorkbook(ctx)
	if err := createSheetContractFragmentation(ctx, f, "Sheet1", items); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	reader, err := createPipeAndWrite(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
}

func createSheetContractFragmentation(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	items []analysis.ContractFragmentation,
) error {
	const maxRowsPerSheet = 65000

	headers := []string{
		"ID", "БИН Заказчика", "Наименование заказчика",
		"БИН Исполнителя", "Наименование исполнителя",
		"Код ЕНС-ТРУ", "Способ закупки", "Регион", "Год",
		"Месяц начала", "Месяц окончания", "Количество месяцев",
		"Количество договоров", "Общая сумма", "Средняя сумма в месяц",
		"Статус", "Причина",
	}

	total := len(items)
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

		styles, err := createContractFragmentationStyles(f)
		if err != nil {
			return err
		}

		if err = writeSheetRows(
			f,
			sheetName,
			items[start:end],
			buildContractFragmentationRow,
			func(f *excelize.File, sheet string, rowIndex int) error {
				return applyContractFragmentationCellStyles(f, sheet, rowIndex, styles)
			},
		); err != nil {
			return err
		}
	}
	return nil
}

type contractFragmentationStyles struct {
	textStyle     int
	numberStyle   int
	currencyStyle int
}

func createContractFragmentationStyles(f *excelize.File) (*contractFragmentationStyles, error) {
	styles, err := createSheetStylesByGroups(
		f,
		styleGroups{
			text:     true,
			number:   true,
			currency: true,
		},
	)
	if err != nil {
		return nil, err
	}

	return &contractFragmentationStyles{
		textStyle:     styles.textStyle,
		numberStyle:   styles.numberStyle,
		currencyStyle: styles.currencyStyle,
	}, nil
}

func buildContractFragmentationRow(item analysis.ContractFragmentation) []any {
	reason := ""
	if item.Reason != nil {
		reason = *item.Reason
	}

	regionName := region.FromInt32(item.RegionID).String()

	var statusText string
	if item.Status >= 0 && int(item.Status) <= 4 {
		statusText = item.Status.String()
	} else {
		statusText = StatusUndefinedStr
	}

	monthNames := []string{
		"", "Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
		"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь",
	}

	monthStart := strconv.Itoa(int(item.MonthStart))
	if item.MonthStart >= 1 && item.MonthStart <= 12 {
		monthStart = monthNames[item.MonthStart]
	}

	monthEnd := strconv.Itoa(int(item.MonthEnd))
	if item.MonthEnd >= 1 && item.MonthEnd <= 12 {
		monthEnd = monthNames[item.MonthEnd]
	}

	return []any{
		item.ID,
		item.CustomerBIN,
		formatters.StringValueOrDash(&item.Customer.NameRu),
		item.SupplierBIN,
		formatters.StringValueOrDash(&item.Supplier.NameRu),
		item.RefEnstruCode,
		item.FaktTradeName,
		regionName,
		item.Year,
		monthStart,
		monthEnd,
		item.MonthsCount,
		item.ContractCount,
		item.TotalSum,
		item.AvgMonthSum,
		statusText,
		reason,
	}
}

func applyContractFragmentationCellStyles(
	f *excelize.File,
	sheet string,
	rowIndex int,
	styles *contractFragmentationStyles,
) error {
	styleRanges := []StyleRange{
		{cellRef("A", rowIndex), cellRef("A", rowIndex), styles.numberStyle}, // ID
		{cellRef("B", rowIndex), cellRef("B", rowIndex), styles.textStyle},   // БИН Заказчика
		{
			cellRef("C", rowIndex),
			cellRef("C", rowIndex),
			styles.textStyle,
		}, // Наименование заказчика
		{cellRef("D", rowIndex), cellRef("D", rowIndex), styles.textStyle}, // БИН Исполнителя
		{
			cellRef("E", rowIndex),
			cellRef("E", rowIndex),
			styles.textStyle,
		}, // Наименование исполнителя
		{cellRef("F", rowIndex), cellRef("F", rowIndex), styles.textStyle},   // Код ЕНС-ТРУ
		{cellRef("G", rowIndex), cellRef("G", rowIndex), styles.textStyle},   // Способ закупки
		{cellRef("H", rowIndex), cellRef("H", rowIndex), styles.textStyle},   // Регион
		{cellRef("I", rowIndex), cellRef("I", rowIndex), styles.numberStyle}, // Год
		{cellRef("J", rowIndex), cellRef("J", rowIndex), styles.textStyle},   // Месяц начала
		{cellRef("K", rowIndex), cellRef("K", rowIndex), styles.textStyle},   // Месяц окончания
		{
			cellRef("L", rowIndex),
			cellRef("L", rowIndex),
			styles.numberStyle,
		}, // Количество месяцев
		{
			cellRef("M", rowIndex),
			cellRef("M", rowIndex),
			styles.numberStyle,
		}, // Количество договоров
		{cellRef("N", rowIndex), cellRef("N", rowIndex), styles.currencyStyle}, // Общая сумма
		{cellRef("O", rowIndex), cellRef("O", rowIndex), styles.currencyStyle}, // Средняя сумма
		{cellRef("P", rowIndex), cellRef("P", rowIndex), styles.textStyle},     // Статус
		{cellRef("Q", rowIndex), cellRef("Q", rowIndex), styles.textStyle},     // Причина
	}

	return ApplyCellStyles(f, sheet, styleRanges)
}
