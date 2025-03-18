package excel

import (
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	"github.com/xuri/excelize/v2"
)

func GenerateContractDiffExcelStream(contractDiffs []models.ContractDiff) (*io.PipeReader, error) {
	f := excelize.NewFile()

	if err := createSheetContractDiff(f, "Sheet1", contractDiffs); err != nil {
		return nil, err
	}
	return createPipeAndWrite(f)
}

func createSheetContractDiff(f *excelize.File, sheet string, contractDiffs []models.ContractDiff) error {
	headers := []string{
		"ID", "Первый договор", "Финальный договор", "Начальная сумма", "Финальная сумма",
		"Разница суммы контракта в %", "Фактическая начальная сумма", "Фактическая финальная сумма",
		"Фактическая разница суммы в %", "БИН Заказчика", "БИН Исполнителя", "Количество доп. соглашений",
		"Статус", "Причина",
	}
	f.NewSheet(sheet)
	if err := f.SetSheetRow(sheet, "A1", &headers); err != nil {
		return err
	}

	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return fmt.Errorf("failed to create text style: %w", err)
	}
	numberStyle, err := f.NewStyle(&excelize.Style{NumFmt: 1})
	if err != nil {
		return fmt.Errorf("failed to create number style: %w", err)
	}
	currencyStyle, err := f.NewStyle(&excelize.Style{NumFmt: 511})
	if err != nil {
		return fmt.Errorf("failed to create currency style: %w", err)
	}
	floatStyle, err := f.NewStyle(&excelize.Style{NumFmt: 2})
	if err != nil {
		return fmt.Errorf("failed to create float style: %w", err)
	}

	for i, diff := range contractDiffs {
		rowIndex := i + 2

		var statusText string
		if diff.Status >= 0 && int(diff.Status) <= 4 {
			statusText = diff.Status.String()
		} else {
			statusText = "Не определен"
		}

		row := []interface{}{
			diff.ID,
			diff.FirstID,
			diff.LastID,
			tools.FloatValueOrDash(diff.FirstContractSum),
			tools.FloatValueOrDash(diff.LastContractSum),
			tools.FloatValueOrDash(diff.ContractSumDiffPercent),
			tools.FloatValueOrDash(diff.FirstFaktSum),
			tools.FloatValueOrDash(diff.LastFaktSum),
			tools.FloatValueOrDash(diff.FaktSumDiffPercent),
			diff.CustomerBIN,
			diff.SupplierBIN,
			diff.ContractCount - 1,
			statusText,
			diff.Reason,
		}
		cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}

		f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("C%d", rowIndex), textStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("J%d", rowIndex), fmt.Sprintf("K%d", rowIndex), textStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("D%d", rowIndex), fmt.Sprintf("E%d", rowIndex), currencyStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("G%d", rowIndex), fmt.Sprintf("H%d", rowIndex), currencyStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("F%d", rowIndex), fmt.Sprintf("I%d", rowIndex), floatStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("L%d", rowIndex), fmt.Sprintf("L%d", rowIndex), numberStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("M%d", rowIndex), fmt.Sprintf("N%d", rowIndex), textStyle)

		// Set hyperlinks on the first and final contract IDs
		f.SetCellHyperLink(sheet, fmt.Sprintf("B%d", rowIndex),
			fmt.Sprintf("https://goszakup.gov.kz/ru/egzcontract/cpublic/show/%d", diff.FirstID), "External")
		f.SetCellHyperLink(sheet, fmt.Sprintf("C%d", rowIndex),
			fmt.Sprintf("https://goszakup.gov.kz/ru/egzcontract/cpublic/show/%d", diff.LastID), "External")
	}

	setColumnWidths(f, sheet, headers)
	return nil
}
