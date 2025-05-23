package excel

import (
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/xuri/excelize/v2"
)

func GenerateCustomerSupplierPairsExcelStream(pairs []models.CustomerSupplierPair) (*io.PipeReader, error) {
	f := excelize.NewFile()
	if err := createSheetCustomerSupplierPairs(f, "Sheet1", pairs); err != nil {
		return nil, err
	}
	return createPipeAndWrite(f)
}

func createSheetCustomerSupplierPairs(f *excelize.File, sheet string, pairs []models.CustomerSupplierPair) error {
	headers := []string{
		"ID", "БИН Заказчика", "БИН Исполнителя", "Количество общих сделок",
		"Процент общих сделок у заказчика %", "Процент общих сделок у поставщика %",
		"Скрытые записи (менее 70% или менее 5 сделок)",
	}
	if _, err := f.NewSheet(sheet); err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}
	if err := f.SetSheetRow(sheet, "A1", &headers); err != nil {
		return fmt.Errorf("failed to set headers: %w", err)
	}

	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return fmt.Errorf("failed to create text style: %w", err)
	}
	numberStyle, err := f.NewStyle(&excelize.Style{NumFmt: 1})
	if err != nil {
		return fmt.Errorf("failed to create number style: %w", err)
	}
	floatStyle, err := f.NewStyle(&excelize.Style{NumFmt: 2})
	if err != nil {
		return fmt.Errorf("failed to create float style: %w", err)
	}

	for i, pair := range pairs {
		rowIndex := i + 2
		row := []interface{}{
			pair.ID,
			pair.CustomerBIN,
			pair.SupplierBIN,
			pair.Count,
			fmt.Sprintf("%.2f", pair.CustomerPercentage),
			fmt.Sprintf("%.2f", pair.SupplierPercentage),
			pair.Hidden,
		}
		cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}

		err = f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("A%d", rowIndex), textStyle)
		if err != nil {
			return fmt.Errorf("failed to set cell style: %w", err)
		}
		err = f.SetCellStyle(sheet, fmt.Sprintf("B%d", rowIndex), fmt.Sprintf("B%d", rowIndex), textStyle)
		if err != nil {
			return fmt.Errorf("failed to set cell style: %w", err)
		}
		err = f.SetCellStyle(sheet, fmt.Sprintf("C%d", rowIndex), fmt.Sprintf("C%d", rowIndex), textStyle)
		if err != nil {
			return fmt.Errorf("failed to set cell style: %w", err)
		}
		err = f.SetCellStyle(sheet, fmt.Sprintf("D%d", rowIndex), fmt.Sprintf("D%d", rowIndex), numberStyle)
		if err != nil {
			return fmt.Errorf("failed to set cell style: %w", err)
		}
		err = f.SetCellStyle(sheet, fmt.Sprintf("E%d", rowIndex), fmt.Sprintf("E%d", rowIndex), floatStyle)
		if err != nil {
			return fmt.Errorf("failed to set cell style: %w", err)
		}
		err = f.SetCellStyle(sheet, fmt.Sprintf("F%d", rowIndex), fmt.Sprintf("F%d", rowIndex), floatStyle)
		if err != nil {
			return fmt.Errorf("failed to set cell style: %w", err)
		}
		err = f.SetCellStyle(sheet, fmt.Sprintf("G%d", rowIndex), fmt.Sprintf("G%d", rowIndex), textStyle)
		if err != nil {
			return fmt.Errorf("failed to set cell style: %w", err)
		}
	}

	setColumnWidths(f, sheet, headers)
	return nil
}
