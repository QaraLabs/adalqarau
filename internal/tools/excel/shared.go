package excel

import (
	"context"
	"fmt"
	"io"

	excelize "github.com/xuri/excelize/v2"
	"google.golang.org/appengine/log"
)

const (
	columnPadding  = 2
	minColumnWidth = 9
)

func setColumnWidths(ctx context.Context, f *excelize.File, sheet string, headers []string) {
	for colIndex, header := range headers {
		column, _ := excelize.ColumnNumberToName(colIndex + 1)
		width := float64(len(header) + columnPadding)
		width = max(width, minColumnWidth)
		err := f.SetColWidth(sheet, column, column, width)
		if err != nil {
			log.Infof(ctx, "failed to set column width for %s: %v\n", column, err)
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

// StyleRange represents a range of cells and the style to apply to them.
type StyleRange struct {
	Start string
	End   string
	Style int
}

// applyCellStyles applies the given style ranges to the specified row in the Excel sheet.
func applyCellStyles(f *excelize.File, sheet string, styleRanges []StyleRange) error {
	for _, sr := range styleRanges {
		if err := f.SetCellStyle(sheet, sr.Start, sr.End, sr.Style); err != nil {
			return fmt.Errorf("failed to set cell style: %w", err)
		}
	}
	return nil
}
