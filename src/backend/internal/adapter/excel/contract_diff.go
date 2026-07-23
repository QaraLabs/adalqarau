package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/formatters"
	"github.com/xuri/excelize/v2"
)

func GenerateContractDiffExcelStream(
	ctx context.Context,
	contractDiffs []analysis.ContractDiff,
) (*io.PipeReader, error) {
	const op = "excel.GenerateContractDiffExcelStream"

	f := newWorkbook(ctx)

	if err := createSheetContractDiff(ctx, f, "Sheet1", contractDiffs); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	reader, err := createPipeAndWrite(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
}

func createSheetContractDiff(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	contractDiffs []analysis.ContractDiff,
) error {
	const maxRowsPerSheet = 32000 // по 2 гиперссылки на строку — в пределах лимита
	// Причина: Excel ограничивает максимум 66,530 гиперссылок на лист. Нельзя превышать лимит из-за большого количества записей с двумя гиперссылками на строку (FirstID, LastID).

	headers := []string{
		"ID", "Первый договор", "Ссылка первый", "Финальный договор", "Ссылка финальный",
		"Начальная сумма", "Финальная сумма", "Разница суммы контракта в %",
		"БИН Заказчика", "БИН Исполнителя", "Количество доп. соглашений",
		"Статус", "Причина", "Дата заключения последнего договора",
	}

	styles, err := createContractDiffStyles(f)
	if err != nil {
		return err
	}

	total := len(contractDiffs)
	numSheets := (total + maxRowsPerSheet - 1) / maxRowsPerSheet

	for sheetIndex := range numSheets {
		if err = processSheet(
			ctx,
			f,
			baseSheet,
			sheetIndex,
			maxRowsPerSheet,
			total,
			contractDiffs,
			headers,
			styles,
		); err != nil {
			return err
		}
	}

	return nil
}

func processSheet(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	sheetIndex, maxRowsPerSheet, total int,
	contractDiffs []analysis.ContractDiff,
	headers []string,
	styles *contractDiffStyles,
) error {
	start := sheetIndex * maxRowsPerSheet
	end := min(start+maxRowsPerSheet, total)

	sheetName, err := createOrRenameIndexedSheet(f, baseSheet, sheetIndex)
	if err != nil {
		return err
	}

	if err = createSheetHeaders(ctx, f, sheetName, headers); err != nil {
		return err
	}

	if err = writeSheetRows(
		f,
		sheetName,
		contractDiffs[start:end],
		buildContractDiffRow,
		func(f *excelize.File, sheet string, rowIndex int) error {
			return applyContractDiffCellStyles(f, sheet, rowIndex, styles)
		},
	); err != nil {
		return err
	}
	return nil
}

type contractDiffStyles struct {
	textStyle     int
	numberStyle   int
	currencyStyle int
	floatStyle    int
}

func createContractDiffStyles(f *excelize.File) (*contractDiffStyles, error) {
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

	return &contractDiffStyles{
		textStyle:     styles.textStyle,
		numberStyle:   styles.numberStyle,
		currencyStyle: styles.currencyStyle,
		floatStyle:    styles.floatStyle,
	}, nil
}

func buildContractDiffRow(diff analysis.ContractDiff) []interface{} {
	var statusText string
	if diff.Status >= 0 && int(diff.Status) <= 4 {
		statusText = diff.Status.String()
	} else {
		statusText = StatusUndefinedStr
	}

	firstURL := fmt.Sprintf("https://goszakup.gov.kz/ru/egzcontract/cpublic/show/%d", diff.FirstID)
	lastURL := fmt.Sprintf("https://goszakup.gov.kz/ru/egzcontract/cpublic/show/%d", diff.LastID)

	return []interface{}{
		diff.ID,
		diff.FirstID,
		firstURL,
		diff.LastID,
		lastURL,
		formatters.FloatValueOrDash(diff.FirstContractSum),
		formatters.FloatValueOrDash(diff.LastContractSum),
		formatters.FloatValueOrDash(diff.ContractSumDiffPercent),
		diff.CustomerBIN,
		diff.SupplierBIN,
		diff.ContractCount - 1,
		statusText,
		diff.Reason,
		formatters.StringValueOrDash(diff.LastContractDate),
	}
}

func applyContractDiffCellStyles(
	f *excelize.File,
	sheet string,
	rowIndex int,
	styles *contractDiffStyles,
) error {
	styleRanges := []StyleRange{
		{
			fmt.Sprintf("A%d", rowIndex),
			fmt.Sprintf("E%d", rowIndex),
			styles.textStyle,
		}, // ID, договоры, ссылки
		{fmt.Sprintf("F%d", rowIndex), fmt.Sprintf("G%d", rowIndex), styles.currencyStyle}, // Суммы
		{
			fmt.Sprintf("H%d", rowIndex),
			fmt.Sprintf("H%d", rowIndex),
			styles.floatStyle,
		}, // Разница %
		{fmt.Sprintf("I%d", rowIndex), fmt.Sprintf("J%d", rowIndex), styles.textStyle}, // БИН
		{
			fmt.Sprintf("K%d", rowIndex),
			fmt.Sprintf("K%d", rowIndex),
			styles.numberStyle,
		}, // Количество
		{
			fmt.Sprintf("L%d", rowIndex),
			fmt.Sprintf("N%d", rowIndex),
			styles.textStyle,
		}, // Статус, Причина, Дата
	}

	return ApplyCellStyles(f, sheet, styleRanges)
}
