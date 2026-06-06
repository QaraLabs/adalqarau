package excel

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/xuri/excelize/v2"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
)

const maxTopReasons = 3

func GenerateSuspiciousContractsExcelStream(
	ctx context.Context,
	items []suspicious_contracts.Contract,
) (*io.PipeReader, error) {
	const op = "excel.GenerateSuspiciousContractsExcelStream"

	f := excelize.NewFile()
	if err := createSheetSuspiciousContracts(ctx, f, "Sheet1", items); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	reader, err := CreatePipeAndWrite(f)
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

	for sheetIndex := range numSheets {
		start := sheetIndex * maxRowsPerSheet
		end := min(start+maxRowsPerSheet, total)

		var sheetName string
		sheetName, err = prepareSuspiciousContractsSheet(f, baseSheet, sheetIndex, headers)
		if err != nil {
			return err
		}

		if err = writeSuspiciousContractsRows(f, sheetName, items[start:end], styles); err != nil {
			return err
		}

		SetColumnWidths(ctx, f, sheetName, headers)
	}
	return nil
}

type suspiciousContractsStyles struct {
	text, number, currency int
}

func createSuspiciousContractsStyles(f *excelize.File) (suspiciousContractsStyles, error) {
	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtText})
	if err != nil {
		return suspiciousContractsStyles{}, fmt.Errorf("failed to create text style: %w", err)
	}
	numberStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtNumber})
	if err != nil {
		return suspiciousContractsStyles{}, fmt.Errorf("failed to create number style: %w", err)
	}
	currencyStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtCurrency})
	if err != nil {
		return suspiciousContractsStyles{}, fmt.Errorf("failed to create currency style: %w", err)
	}
	return suspiciousContractsStyles{
		text:     textStyle,
		number:   numberStyle,
		currency: currencyStyle,
	}, nil
}

func prepareSuspiciousContractsSheet(
	f *excelize.File,
	baseSheet string,
	sheetIndex int,
	headers []string,
) (string, error) {
	var sheetName string
	if sheetIndex == 0 {
		sheetName = fmt.Sprintf("%s_%d", baseSheet, 1)
		if err := f.SetSheetName("Sheet1", sheetName); err != nil {
			return "", fmt.Errorf("failed to rename Sheet1: %w", err)
		}
	} else {
		sheetName = fmt.Sprintf("%s_%d", baseSheet, sheetIndex+1)
		if _, err := f.NewSheet(sheetName); err != nil {
			return "", fmt.Errorf("failed to create sheet: %w", err)
		}
	}
	if err := f.SetSheetRow(sheetName, "A1", &headers); err != nil {
		return "", fmt.Errorf("failed to set headers: %w", err)
	}
	return sheetName, nil
}

func writeSuspiciousContractsRows(
	f *excelize.File,
	sheetName string,
	items []suspicious_contracts.Contract,
	styles suspiciousContractsStyles,
) error {
	for i, item := range items {
		rowIndex := i + headerRowOffset
		row := buildSuspiciousContractRow(item)
		cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
		if err := f.SetSheetRow(sheetName, cell, &row); err != nil {
			return err
		}

		styleRanges := []StyleRange{
			{cellRef("A", rowIndex), cellRef("B", rowIndex), styles.text},     // Номер / ID
			{cellRef("C", rowIndex), cellRef("D", rowIndex), styles.text},     // БИН
			{cellRef("E", rowIndex), cellRef("E", rowIndex), styles.currency}, // Сумма
			{cellRef("F", rowIndex), cellRef("F", rowIndex), styles.number},   // ID статуса
			{cellRef("G", rowIndex), cellRef("G", rowIndex), styles.number},   // Балл
			{cellRef("H", rowIndex), cellRef("H", rowIndex), styles.text},     // Уровень
			{cellRef("I", rowIndex), cellRef("K", rowIndex), styles.text},     // Причины
			{cellRef("L", rowIndex), cellRef("L", rowIndex), styles.text},     // Дата
		}
		if err := ApplyCellStyles(f, sheetName, styleRanges); err != nil {
			return err
		}
	}
	return nil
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
