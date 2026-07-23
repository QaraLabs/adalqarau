package excel

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/xuri/excelize/v2"

	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
)

const maxTopReasons = 3

func GenerateSuspiciousContractsExcelStream(
	ctx context.Context,
	items []suspicious_contracts.Contract,
) (*io.PipeReader, error) {
	const op = "excel.GenerateSuspiciousContractsExcelStream"

	f := newWorkbook(ctx)
	if err := createSheetSuspiciousContracts(ctx, f, "Sheet1", items); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	reader, err := createPipeAndWrite(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
}

func createSheetSuspiciousContracts(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	items []suspicious_contracts.Contract,
) error {
	const maxRowsPerSheet = 65000

	headers := []string{
		"Номер договора", "ID договора",
		"БИН заказчика", "БИН поставщика",
		"Сумма договора", "ID статуса",
		"Балл риска", "Уровень риска",
		"Причина 1", "Причина 2", "Причина 3",
		"Дата обновления",
	}

	total := len(items)
	if total == 0 {
		return nil
	}

	styles, err := createSuspiciousContractsStyles(f)
	if err != nil {
		return err
	}

	numSheets := (total + maxRowsPerSheet - 1) / maxRowsPerSheet
	var sheetName string

	for sheetIndex := range numSheets {
		start := sheetIndex * maxRowsPerSheet
		end := min(start+maxRowsPerSheet, total)

		sheetName, err = createOrRenameIndexedSheet(f, baseSheet, sheetIndex)
		if err != nil {
			return err
		}

		if err = createSheetHeaders(ctx, f, sheetName, headers); err != nil {
			return err
		}

		if err = writeSheetRows(
			f,
			sheetName,
			items[start:end],
			buildSuspiciousContractRow,
			func(f *excelize.File, sheet string, rowIndex int) error {
				styleRanges := []StyleRange{
					{cellRef("A", rowIndex), cellRef("B", rowIndex), styles.text},
					{cellRef("C", rowIndex), cellRef("D", rowIndex), styles.text},
					{cellRef("E", rowIndex), cellRef("E", rowIndex), styles.currency},
					{cellRef("F", rowIndex), cellRef("F", rowIndex), styles.number},
					{cellRef("G", rowIndex), cellRef("G", rowIndex), styles.number},
					{cellRef("H", rowIndex), cellRef("H", rowIndex), styles.text},
					{cellRef("I", rowIndex), cellRef("K", rowIndex), styles.text},
					{cellRef("L", rowIndex), cellRef("L", rowIndex), styles.text},
				}
				return ApplyCellStyles(f, sheet, styleRanges)
			},
		); err != nil {
			return err
		}
	}
	return nil
}

type suspiciousContractsStyles struct {
	text, number, currency int
}

func createSuspiciousContractsStyles(f *excelize.File) (suspiciousContractsStyles, error) {
	styles, err := createSheetStylesByGroups(
		f,
		styleGroups{
			text:     true,
			number:   true,
			currency: true,
		},
	)
	if err != nil {
		return suspiciousContractsStyles{}, err
	}

	return suspiciousContractsStyles{
		text:     styles.text,
		number:   styles.number,
		currency: styles.currency,
		// float style intentionally not used for suspicious contracts
	}, nil
}

func buildSuspiciousContractRow(item suspicious_contracts.Contract) []any {
	reasons := make([]string, maxTopReasons)
	for i, r := range item.TopReasons {
		if i >= maxTopReasons {
			break
		}
		reasons[i] = r
	}

	return []any{
		item.ContractNumber,
		item.ContractID,
		item.CustomerBIN,
		item.SupplierBIN,
		item.ContractSum,
		item.StatusID,
		item.Score,
		riskLevelRu(item.RiskLevel),
		reasons[0],
		reasons[1],
		reasons[2],
		item.LastUpdateDate.Format("2006-01-02 15:04:05"),
	}
}

func riskLevelRu(level string) string {
	switch strings.ToLower(level) {
	case "high":
		return "Высокий"
	case "medium":
		return "Средний"
	case "low":
		return "Низкий"
	default:
		return level
	}
}
