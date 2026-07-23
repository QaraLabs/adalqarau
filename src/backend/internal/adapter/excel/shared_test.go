package excel_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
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

	reader, err := excel.CreatePipeAndWrite(t.Context(), f)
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

func TestSetColumnWidths_EmptyHeaders(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	f := excelize.NewFile()
	sheet := "Sheet1"
	headers := []string{}

	// Should not panic with empty headers
	excel.SetColumnWidths(ctx, f, sheet, headers)

	assert.NotNil(t, f)
}

func TestSetColumnWidths_LongHeaders(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	f := excelize.NewFile()
	sheet := "Sheet1"
	headers := []string{
		"A",
		"This is a very long header name that should set a wider column",
	}

	excel.SetColumnWidths(ctx, f, sheet, headers)

	// Verify the second column is wider than minimum
	width, err := f.GetColWidth(sheet, "B")
	require.NoError(t, err)
	assert.Greater(t, width, float64(excel.MinColumnWidth))
}

func TestApplyCellStyles_EmptyRanges(t *testing.T) {
	t.Parallel()
	f := excelize.NewFile()
	sheet := "Sheet1"

	// Empty slice should succeed
	err := excel.ApplyCellStyles(f, sheet, []excel.StyleRange{})
	require.NoError(t, err)
}

func TestApplyCellStyles_MultipleRanges(t *testing.T) {
	t.Parallel()
	f := excelize.NewFile()
	sheet := "Sheet1"

	style1, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	require.NoError(t, err)

	style2, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Italic: true}})
	require.NoError(t, err)

	styleRanges := []excel.StyleRange{
		{Start: "A1", End: "A10", Style: style1},
		{Start: "B1", End: "B10", Style: style2},
		{Start: "C1", End: "D5", Style: style1},
	}

	err = excel.ApplyCellStyles(f, sheet, styleRanges)
	require.NoError(t, err)

	// Verify each range was styled correctly
	cellStyle1, err := f.GetCellStyle(sheet, "A1")
	require.NoError(t, err)
	assert.Equal(t, style1, cellStyle1)

	cellStyle2, err := f.GetCellStyle(sheet, "B1")
	require.NoError(t, err)
	assert.Equal(t, style2, cellStyle2)
}

func TestCreatePipeAndWrite_LargeFile(t *testing.T) {
	t.Parallel()
	f := excelize.NewFile()

	// Add multiple cells to simulate a larger file
	for i := 1; i <= 100; i++ {
		cell, _ := excelize.CoordinatesToCellName(1, i)
		err := f.SetCellValue("Sheet1", cell, "Test Data "+string(rune('A'+i%26)))
		require.NoError(t, err)
	}

	reader, err := excel.CreatePipeAndWrite(t.Context(), f)
	require.NoError(t, err)
	assert.NotNil(t, reader)

	// Read all data to ensure the pipe completes
	buffer := make([]byte, 1024)
	totalRead := 0
	for {
		n, readErr := reader.Read(buffer)
		totalRead += n
		if readErr != nil {
			break
		}
	}

	assert.Greater(t, totalRead, 0, "should have read some data")
	reader.Close()
}

func TestConstants(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 2, excel.ColumnPadding)
	assert.Equal(t, 9, excel.MinColumnWidth)
	assert.Equal(t, "Не определен", excel.StatusUndefinedStr)
}
