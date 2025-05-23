package excel

import (
	"fmt"
	"io"

	"github.com/xuri/excelize/v2"
)

func setColumnWidths(f *excelize.File, sheet string, headers []string) {
	for colIndex, header := range headers {
		column, _ := excelize.ColumnNumberToName(colIndex + 1)
		width := float64(len(header) + 2)
		if width < 9 {
			width = 9
		}
		err := f.SetColWidth(sheet, column, column, width)
		if err != nil {
			fmt.Printf("failed to set column width for %s: %v\n", column, err)
		}
	}
}

func createPipeAndWrite(f *excelize.File) (*io.PipeReader, error) {
	reader, writer := io.Pipe()
	go func() {
		defer writer.Close()
		if err := f.Write(writer); err != nil {
			writer.CloseWithError(fmt.Errorf("failed to write excel data: %w", err))
		}
	}()
	return reader, nil
}
