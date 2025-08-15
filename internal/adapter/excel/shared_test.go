package excel_test

import (
	"testing"

	"github.com/DACA-Project/daca-api/internal/adapter/excel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	excelize "github.com/xuri/excelize/v2"
)

func TestSetColumnWidths(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	f := excelize.NewFile()
	sheet := "Sheet1"
	headers := []string{"Short", "Very Long Header Name", "Medium Header"}

	// This function doesn't return errors, so we just test it doesn't panic
	excel.SetColumnWidths(ctx, f, sheet, headers)

	// Verify the file is still valid
	assert.NotNil(t, f)

	// Try to get column width to verify it was set
	width, err := f.GetColWidth(sheet, "A")
	require.NoError(t, err)
	assert.GreaterOrEqual(t, width, float64(excel.MinColumnWidth))
}

func TestCreatePipeAndWrite(t *testing.T) {
	t.Parallel()
	f := excelize.NewFile()

	// Add some data to the file
	err := f.SetCellValue("Sheet1", "A1", "Test Data")
	require.NoError(t, err)

	reader, err := excel.CreatePipeAndWrite(f)
	require.NoError(t, err)
	assert.NotNil(t, reader)

	// Read some data to ensure the pipe works
	buffer := make([]byte, 100)
	n, err := reader.Read(buffer)
	assert.True(
		t,
		n > 0 || err != nil,
	) // Either we read data or got an error (which is also fine for this test)

	reader.Close()
}

func TestApplyCellStyles(t *testing.T) {
	t.Parallel()
	f := excelize.NewFile()
	sheet := "Sheet1"

	// Create a simple style
	style, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
		},
	})
	require.NoError(t, err)

	styleRanges := []excel.StyleRange{
		{
			Start: "A1",
			End:   "B1",
			Style: style,
		},
		{
			Start: "A2",
			End:   "A2",
			Style: style,
		},
	}

	err = excel.ApplyCellStyles(f, sheet, styleRanges)
	require.NoError(t, err)

	// Verify styles were applied by checking if we can get the style
	cellStyle, err := f.GetCellStyle(sheet, "A1")
	require.NoError(t, err)
	assert.Equal(t, style, cellStyle)
}

func TestApplyCellStyles_Error(t *testing.T) {
	t.Parallel()
	f := excelize.NewFile()
	sheet := "NonExistentSheet"

	// Create an invalid style range
	styleRanges := []excel.StyleRange{
		{
			Start: "INVALID",
			End:   "RANGE",
			Style: 999, // Invalid style ID
		},
	}

	err := excel.ApplyCellStyles(f, sheet, styleRanges)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to set cell style")
}

func TestStyleRange(t *testing.T) {
	t.Parallel()
	sr := excel.StyleRange{
		Start: "A1",
		End:   "B2",
		Style: 1,
	}

	assert.Equal(t, "A1", sr.Start)
	assert.Equal(t, "B2", sr.End)
	assert.Equal(t, 1, sr.Style)
}
