package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/formatters"
	"github.com/xuri/excelize/v2"
)

func GenerateProblematicContractsExcelStream(
	ctx context.Context,
	contracts []analysis.ProblematicContract,
) (*io.PipeReader, error) {
	const op = "excel.GenerateProblematicContractsExcelStream"

	f := excelize.NewFile()
	if err := createSheetProblematicContracts(ctx, f, "Sheet1", contracts); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	reader, err := CreatePipeAndWrite(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
}

func createSheetProblematicContracts(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	contracts []analysis.ProblematicContract,
) error {
	const maxRowsPerSheet = 1048575 // Excel max rows - 1 for header

	headers := []string{
		"ID",
		"Номер договора",
		"Дата создания договора",
		"Дата оплаты договора",
		"Сумма оплаты",
		"Типа актов",
		"Фактическое торговое наименование",
		"БИН Заказчика",
		"БИН Исполнителя",
		"Статус",
		"Причина",
		"Дата заключения последнего договора",
	}

	total := len(contracts)
	if total == 0 {
		return nil
	}

	numSheets := (total + maxRowsPerSheet - 1) / maxRowsPerSheet

	for sheetIndex := range numSheets {
		start := sheetIndex * maxRowsPerSheet
		end := min(start+maxRowsPerSheet, total)

		sheetName, err := createOrRenameProblematicSheet(f, baseSheet, sheetIndex)
		if err != nil {
			return err
		}

		if err = f.SetSheetRow(sheetName, "A1", &headers); err != nil {
			return fmt.Errorf("failed to set headers: %w", err)
		}

		styles, err := createProblematicContractStyles(f)
		if err != nil {
			return err
		}

		for i, contract := range contracts[start:end] {
			rowIndex := i + headerRowOffset
			row := buildProblematicContractRow(contract)
			cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
			if err = f.SetSheetRow(sheetName, cell, &row); err != nil {
				return err
			}

			if err = applyProblematicContractCellStyles(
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

func createOrRenameProblematicSheet(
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

type problematicContractStyles struct {
	textStyle  int
	floatStyle int
}

func createProblematicContractStyles(f *excelize.File) (*problematicContractStyles, error) {
	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtText})
	if err != nil {
		return nil, fmt.Errorf("failed to create text style: %w", err)
	}
	floatStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtFloat})
	if err != nil {
		return nil, fmt.Errorf("failed to create float style: %w", err)
	}

	return &problematicContractStyles{
		textStyle:  textStyle,
		floatStyle: floatStyle,
	}, nil
}

func buildProblematicContractRow(contract analysis.ProblematicContract) []interface{} {
	var statusText string
	if contract.Status >= 0 && int(contract.Status) <= 4 {
		statusText = contract.Status.String()
	} else {
		statusText = StatusUndefinedStr
	}

	return []interface{}{
		contract.ID,
		contract.ContractNumberSys,
		contract.CrDate,
		contract.PayDate,
		contract.PaySum,
		fmt.Sprintf("%v", contract.ActTypes),
		contract.FaktTradeName,
		contract.CustomerBIN,
		contract.SupplierBIN,
		statusText,
		formatters.StringValueOrDash(contract.Reason),
		formatters.StringValueOrDash(contract.LastContractDate),
	}
}

func applyProblematicContractCellStyles(
	f *excelize.File,
	sheet string,
	rowIndex int,
	styles *problematicContractStyles,
) error {
	styleRanges := []StyleRange{
		{fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("B%d", rowIndex), styles.textStyle},
		{fmt.Sprintf("C%d", rowIndex), fmt.Sprintf("D%d", rowIndex), styles.textStyle},
		{fmt.Sprintf("E%d", rowIndex), fmt.Sprintf("E%d", rowIndex), styles.floatStyle},
		{fmt.Sprintf("F%d", rowIndex), fmt.Sprintf("I%d", rowIndex), styles.textStyle},
		{fmt.Sprintf("J%d", rowIndex), fmt.Sprintf("J%d", rowIndex), styles.textStyle},
		{fmt.Sprintf("K%d", rowIndex), fmt.Sprintf("L%d", rowIndex), styles.textStyle},
	}

	return ApplyCellStyles(f, sheet, styleRanges)
}
