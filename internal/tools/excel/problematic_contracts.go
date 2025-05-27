package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/models"
	excelize "github.com/xuri/excelize/v2"
)

func GenerateProblematicContractsExcelStream(
	ctx context.Context,
	contracts []models.ProblematicContract,
) (*io.PipeReader, error) {
	f := excelize.NewFile()
	if err := createSheetProblematicContracts(ctx, f, "Sheet1", contracts); err != nil {
		return nil, err
	}
	return createPipeAndWrite(f)
}

func createSheetProblematicContracts(
	ctx context.Context,
	f *excelize.File,
	sheet string,
	contracts []models.ProblematicContract,
) error {
	headers := []string{
		"ID", "Номер договора", "Дата создания договора", "Дата оплаты договора", "Сумма оплаты", "Типа актов", "Фактическое торговое наименование", "БИН Заказчика", "БИН Исполнителя", "Статус", "Причина",
	}

	if _, err := f.NewSheet(sheet); err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}
	if err := f.SetSheetRow(sheet, "A1", &headers); err != nil {
		return fmt.Errorf("failed to set headers: %w", err)
	}

	styles, err := createProblematicContractStyles(f)
	if err != nil {
		return err
	}

	for i, contract := range contracts {
		rowIndex := i + headerRowOffset
		row := buildProblematicContractRow(contract)
		cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
		if err = f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}

		if err = applyProblematicContractCellStyles(f, sheet, rowIndex, styles); err != nil {
			return err
		}
	}

	setColumnWidths(ctx, f, sheet, headers)
	return nil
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

func buildProblematicContractRow(contract models.ProblematicContract) []interface{} {
	var statusText string
	if contract.Status >= 0 && int(contract.Status) <= 4 {
		statusText = contract.Status.String()
	} else {
		statusText = "Не определен"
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
		contract.Reason,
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
		{fmt.Sprintf("K%d", rowIndex), fmt.Sprintf("K%d", rowIndex), styles.textStyle},
	}

	return applyCellStyles(f, sheet, styleRanges)
}
