package excel

import (
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/xuri/excelize/v2"
)

func GenerateProblematicContractsExcelStream(contracts []models.ProblematicContract) (*io.PipeReader, error) {
	f := excelize.NewFile()
	if err := createSheetProblematicContracts(f, "Sheet1", contracts); err != nil {
		return nil, err
	}
	return createPipeAndWrite(f)
}

func createSheetProblematicContracts(f *excelize.File, sheet string, contracts []models.ProblematicContract) error {
	headers := []string{
		"ID", "Номер договора", "Дата создания договора", "Дата оплаты договора", "Сумма оплаты", "Типа актов", "Фактическое торговое наименование", "БИН Заказчика", "БИН Исполнителя",
	}

	f.NewSheet(sheet)
	if err := f.SetSheetRow(sheet, "A1", &headers); err != nil {
		return err
	}

	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return fmt.Errorf("failed to create text style: %w", err)
	}
	floatStyle, err := f.NewStyle(&excelize.Style{NumFmt: 2})
	if err != nil {
		return fmt.Errorf("failed to create float style: %w", err)
	}

	for i, contract := range contracts {
		rowIndex := i + 2
		row := []interface{}{
			contract.ID,
			contract.ContractNumberSys,
			contract.CrDate,
			contract.PayDate,
			contract.PaySum,
			fmt.Sprintf("%v", contract.ActTypes),
			contract.FaktTradeName,
			contract.CustomerBIN,
			contract.SupplierBIN,
		}
		cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}

		f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("B%d", rowIndex), textStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("C%d", rowIndex), fmt.Sprintf("D%d", rowIndex), textStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("E%d", rowIndex), fmt.Sprintf("E%d", rowIndex), floatStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("F%d", rowIndex), fmt.Sprintf("I%d", rowIndex), textStyle)
	}

	setColumnWidths(f, sheet, headers)
	return nil
}
