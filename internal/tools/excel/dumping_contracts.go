package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	excelize "github.com/xuri/excelize/v2"
)

func GenerateDumpingContractsExcelStream(
	ctx context.Context,
	dumpingContracts []models.DumpingContract,
) (*io.PipeReader, error) {
	f := excelize.NewFile()
	if err := createSheetDumpingContracts(ctx, f, "Sheet1", dumpingContracts); err != nil {
		return nil, err
	}
	return createPipeAndWrite(f)
}

func createSheetDumpingContracts(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	dumpingContracts []models.DumpingContract,
) error {
	const maxRowsPerSheet = 66530 // Excel hyperlink limit per sheet

	headers := []string{
		"ID", "Номер договора", "Процент демпинга %", "Запланированная сумма",
		"Сумма договора", "Фактическое торговое наименование", "БИН Заказчика",
		"БИН Исполнителя", "Регион ID", "Год", "Статус", "Причина", "Дата создания",
		"Дата заключения последнего договора",
	}

	total := len(dumpingContracts)
	if total == 0 {
		return nil
	}

	numSheets := (total + maxRowsPerSheet - 1) / maxRowsPerSheet

	for sheetIndex := range numSheets {
		start := sheetIndex * maxRowsPerSheet
		end := min(start+maxRowsPerSheet, total)

		sheetName, err := createOrRenameDumpingSheet(f, baseSheet, sheetIndex)
		if err != nil {
			return err
		}

		if err = f.SetSheetRow(sheetName, "A1", &headers); err != nil {
			return fmt.Errorf("failed to set headers: %w", err)
		}

		styles, err := createDumpingContractStyles(f)
		if err != nil {
			return err
		}

		for i, contract := range dumpingContracts[start:end] {
			rowIndex := i + headerRowOffset
			row := buildDumpingContractRow(contract)
			cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
			if err = f.SetSheetRow(sheetName, cell, &row); err != nil {
				return err
			}

			if err = applyDumpingContractCellStyles(f, sheetName, rowIndex, styles); err != nil {
				return err
			}

			if err = setDumpingContractHyperlinks(f, sheetName, rowIndex, contract); err != nil {
				return err
			}
		}

		setColumnWidths(ctx, f, sheetName, headers)
	}
	return nil
}

func createOrRenameDumpingSheet(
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

type dumpingContractStyles struct {
	textStyle     int
	numberStyle   int
	currencyStyle int
	floatStyle    int
}

func createDumpingContractStyles(f *excelize.File) (*dumpingContractStyles, error) {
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

	return &dumpingContractStyles{
		textStyle:     textStyle,
		numberStyle:   numberStyle,
		currencyStyle: currencyStyle,
		floatStyle:    floatStyle,
	}, nil
}

func buildDumpingContractRow(contract models.DumpingContract) []interface{} {
	return []interface{}{
		contract.ID,
		contract.ContractNumberSys,
		fmt.Sprintf("%.2f", contract.DumpingPercentage),
		contract.TotalPlannedSum,
		contract.TotalContractSum,
		contract.FaktTradeName,
		contract.CustomerBIN,
		contract.SupplierBIN,
		contract.RegionID,
		contract.Year,
		contract.Status,
		tools.StringValueOrDash(&contract.Reason),
		contract.CreatedAt,
		tools.StringValueOrDash(contract.LastContractDate),
	}
}

func applyDumpingContractCellStyles(
	f *excelize.File,
	sheet string,
	rowIndex int,
	styles *dumpingContractStyles,
) error {
	styleRanges := []StyleRange{
		{fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("A%d", rowIndex), styles.textStyle}, // ID
		{
			fmt.Sprintf("B%d", rowIndex),
			fmt.Sprintf("B%d", rowIndex),
			styles.textStyle,
		}, // Номер договора
		{
			fmt.Sprintf("C%d", rowIndex),
			fmt.Sprintf("C%d", rowIndex),
			styles.floatStyle,
		}, // Процент демпинга
		{fmt.Sprintf("D%d", rowIndex), fmt.Sprintf("E%d", rowIndex), styles.currencyStyle}, // Суммы
		{
			fmt.Sprintf("F%d", rowIndex),
			fmt.Sprintf("F%d", rowIndex),
			styles.textStyle,
		}, // Фактическое торговое наименование
		{
			fmt.Sprintf("G%d", rowIndex),
			fmt.Sprintf("H%d", rowIndex),
			styles.textStyle,
		}, // БИН заказчика и поставщика
		{
			fmt.Sprintf("I%d", rowIndex),
			fmt.Sprintf("J%d", rowIndex),
			styles.numberStyle,
		}, // Регион ID и Год
		{
			fmt.Sprintf("K%d", rowIndex),
			fmt.Sprintf("K%d", rowIndex),
			styles.numberStyle,
		}, // Статус
		{
			fmt.Sprintf("L%d", rowIndex),
			fmt.Sprintf("L%d", rowIndex),
			styles.textStyle,
		}, // Причина
		{
			fmt.Sprintf("M%d", rowIndex),
			fmt.Sprintf("M%d", rowIndex),
			styles.textStyle,
		}, // Дата создания
		{
			fmt.Sprintf("N%d", rowIndex),
			fmt.Sprintf("N%d", rowIndex),
			styles.textStyle,
		}, // Дата заключения последнего договора
	}

	return applyCellStyles(f, sheet, styleRanges)
}

func setDumpingContractHyperlinks(
	f *excelize.File,
	sheet string,
	rowIndex int,
	contract models.DumpingContract,
) error {
	contractCell := fmt.Sprintf("B%d", rowIndex)
	contractURL := fmt.Sprintf(
		"https://goszakup.gov.kz/ru/egzcontract/cpublic/show/%d",
		contract.ID,
	)
	if err := f.SetCellHyperLink(sheet, contractCell, contractURL, "External"); err != nil {
		return fmt.Errorf("failed to set contract hyperlink: %w", err)
	}

	return nil
}
