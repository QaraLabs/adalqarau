package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/region"

	"github.com/xuri/excelize/v2"
)

func GenerateFrequentCobiddersExcelStream(
	ctx context.Context,
	cobidders []analysis.FrequentCobidder,
) (*io.PipeReader, error) {
	f := excelize.NewFile()
	if err := createSheetFrequentCobidders(ctx, f, "Sheet1", cobidders); err != nil {
		return nil, err
	}
	return CreatePipeAndWrite(f)
}

func createSheetFrequentCobidders(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	cobidders []analysis.FrequentCobidder,
) error {
	const maxRowsPerSheet = 1048575 // Excel max rows - 1 for header

	headers := []string{
		"ID", "БИН Участника 1", "БИН Участника 2", "Количество совместных тендеров",
		"Всего тендеров участника 1", "Всего тендеров участника 2",
		"Процент участника 1 %", "Процент участника 2 %", "Макс. процент %",
		"Регион", "Год", "Статус", "Причина",
	}

	total := len(cobidders)
	if total == 0 {
		return nil
	}

	numSheets := (total + maxRowsPerSheet - 1) / maxRowsPerSheet

	for sheetIndex := range numSheets {
		start := sheetIndex * maxRowsPerSheet
		end := min(start+maxRowsPerSheet, total)

		sheetName, err := createOrRenameFrequentCobiddersSheet(f, baseSheet, sheetIndex)
		if err != nil {
			return err
		}

		if err = f.SetSheetRow(sheetName, "A1", &headers); err != nil {
			return fmt.Errorf("failed to set headers: %w", err)
		}

		styles, err := createFrequentCobiddersStyles(f)
		if err != nil {
			return err
		}

		for i, cobidder := range cobidders[start:end] {
			rowIndex := i + headerRowOffset
			row := buildFrequentCobidderRow(cobidder)
			cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
			if err = f.SetSheetRow(sheetName, cell, &row); err != nil {
				return err
			}

			if err = applyFrequentCobidderCellStyles(f, sheetName, rowIndex, styles); err != nil {
				return err
			}
		}

		SetColumnWidths(ctx, f, sheetName, headers)
	}
	return nil
}

func createOrRenameFrequentCobiddersSheet(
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

type frequentCobiddersStyles struct {
	textStyle   int
	numberStyle int
	floatStyle  int
}

func createFrequentCobiddersStyles(f *excelize.File) (*frequentCobiddersStyles, error) {
	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtText})
	if err != nil {
		return nil, fmt.Errorf("failed to create text style: %w", err)
	}
	numberStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtNumber})
	if err != nil {
		return nil, fmt.Errorf("failed to create number style: %w", err)
	}
	floatStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtFloat})
	if err != nil {
		return nil, fmt.Errorf("failed to create float style: %w", err)
	}

	return &frequentCobiddersStyles{
		textStyle:   textStyle,
		numberStyle: numberStyle,
		floatStyle:  floatStyle,
	}, nil
}

func buildFrequentCobidderRow(cobidder analysis.FrequentCobidder) []interface{} {
	reason := ""
	if cobidder.Reason != nil {
		reason = *cobidder.Reason
	}

	// Convert region ID to name
	regionName := region.FromInt32(cobidder.RegionID).String()

	// Convert status to text
	status := int(cobidder.Status)
	var statusText string
	if status >= 0 && status <= 4 {
		statusText = common.IndicatorStatus(status).String()
	} else {
		statusText = StatusUndefinedStr
	}

	return []interface{}{
		cobidder.ID,
		cobidder.ParticipantBIN1,
		cobidder.ParticipantBIN2,
		cobidder.JointTenderCount,
		cobidder.Participant1Total,
		cobidder.Participant2Total,
		fmt.Sprintf("%.2f", cobidder.Participant1Percentage),
		fmt.Sprintf("%.2f", cobidder.Participant2Percentage),
		fmt.Sprintf("%.2f", cobidder.MaxPercentage),
		regionName,
		cobidder.Year,
		statusText,
		reason,
	}
}

func applyFrequentCobidderCellStyles(
	f *excelize.File,
	sheet string,
	rowIndex int,
	styles *frequentCobiddersStyles,
) error {
	styleRanges := []StyleRange{
		{fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("A%d", rowIndex), styles.textStyle}, // ID
		{fmt.Sprintf("B%d", rowIndex), fmt.Sprintf("B%d", rowIndex), styles.textStyle}, // BIN 1
		{fmt.Sprintf("C%d", rowIndex), fmt.Sprintf("C%d", rowIndex), styles.textStyle}, // BIN 2
		{
			fmt.Sprintf("D%d", rowIndex),
			fmt.Sprintf("D%d", rowIndex),
			styles.numberStyle,
		}, // Joint count
		{fmt.Sprintf("E%d", rowIndex), fmt.Sprintf("E%d", rowIndex), styles.numberStyle}, // Total 1
		{fmt.Sprintf("F%d", rowIndex), fmt.Sprintf("F%d", rowIndex), styles.numberStyle}, // Total 2
		{
			fmt.Sprintf("G%d", rowIndex),
			fmt.Sprintf("G%d", rowIndex),
			styles.floatStyle,
		}, // Percentage 1
		{
			fmt.Sprintf("H%d", rowIndex),
			fmt.Sprintf("H%d", rowIndex),
			styles.floatStyle,
		}, // Percentage 2
		{
			fmt.Sprintf("I%d", rowIndex),
			fmt.Sprintf("I%d", rowIndex),
			styles.floatStyle,
		}, // Max percentage
		{
			fmt.Sprintf("J%d", rowIndex),
			fmt.Sprintf("J%d", rowIndex),
			styles.textStyle,
		}, // Region (text)
		{fmt.Sprintf("K%d", rowIndex), fmt.Sprintf("K%d", rowIndex), styles.numberStyle}, // Year
		{
			fmt.Sprintf("L%d", rowIndex),
			fmt.Sprintf("L%d", rowIndex),
			styles.textStyle,
		}, // Status (text)
		{fmt.Sprintf("M%d", rowIndex), fmt.Sprintf("M%d", rowIndex), styles.textStyle}, // Reason
	}

	return ApplyCellStyles(f, sheet, styleRanges)
}
