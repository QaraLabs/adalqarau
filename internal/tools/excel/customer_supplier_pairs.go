package excel

import (
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/xuri/excelize/v2"
)

func GenerateCustomerSupplierPairsExcelStream(pairs []models.CustomerSupplierPair) (*io.PipeReader, error) {
	f := excelize.NewFile()
	sheet := "Sheet1"
	f.NewSheet(sheet)

	headers := []string{
		"ID", "БИН Заказчика", "БИН Исполнителя", "Количество общих сделок",
		"Процент общих сделок у заказчика %", "Процент общих сделок у поставщика %",
	}
	f.SetSheetRow(sheet, "A1", &headers)

	textStyle, err := f.NewStyle(&excelize.Style{
		NumFmt: 49,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create text style: %w", err)
	}

	numberStyle, err := f.NewStyle(&excelize.Style{
		NumFmt: 1,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create number style: %w", err)
	}

	floatStyle, err := f.NewStyle(&excelize.Style{
		NumFmt: 2,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create float style: %w", err)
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
		}
		cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
		f.SetSheetRow(sheet, cell, &row)

		f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("A%d", rowIndex), textStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("B%d", rowIndex), fmt.Sprintf("B%d", rowIndex), textStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("C%d", rowIndex), fmt.Sprintf("C%d", rowIndex), textStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("D%d", rowIndex), fmt.Sprintf("D%d", rowIndex), numberStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("E%d", rowIndex), fmt.Sprintf("E%d", rowIndex), floatStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("F%d", rowIndex), fmt.Sprintf("F%d", rowIndex), floatStyle)
	}

	for colIndex, header := range headers {
		column, _ := excelize.ColumnNumberToName(colIndex + 1)
		width := float64(len(header) + 2)
		if width < 9 {
			width = 9
		}
		f.SetColWidth(sheet, column, column, width)
	}

	reader, writer := io.Pipe()
	go func() {
		defer writer.Close()
		if err := f.Write(writer); err != nil {
			writer.CloseWithError(fmt.Errorf("failed to write excel data: %w", err))
		}
	}()
	return reader, nil
}
