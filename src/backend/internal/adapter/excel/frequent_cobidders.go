package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"

	"github.com/xuri/excelize/v2"
)

func GenerateFrequentCobiddersExcelStream(
	ctx context.Context,
	cobidders []analysis.FrequentCobidder,
	participantCount int32,
) (*io.PipeReader, error) {
	const op = "excel.GenerateFrequentCobiddersExcelStream"

	f := excelize.NewFile()
	if err := createSheetFrequentCobidders(
		ctx,
		f,
		"Sheet1",
		cobidders,
		participantCount,
	); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	reader, err := CreatePipeAndWrite(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
}

// FrequentCobiddersMultiSheetData holds data for multi-sheet export.
type FrequentCobiddersMultiSheetData struct {
	PairsAllTime   []analysis.FrequentCobidder
	TriplesAllTime []analysis.FrequentCobidder
	PairsYearly    []analysis.FrequentCobidder
	TriplesYearly  []analysis.FrequentCobidder
}

// GenerateFrequentCobiddersMultiSheetExcelStream generates Excel with 4 sheets:
// - "Пары (за все время)" (pairs all-time)
// - "Тройки (за все время)" (triples all-time)
// - "Пары (по годам)" (pairs yearly)
// - "Тройки (по годам)" (triples yearly).
func GenerateFrequentCobiddersMultiSheetExcelStream(
	ctx context.Context,
	data FrequentCobiddersMultiSheetData,
) (*io.PipeReader, error) {
	const op = "excel.GenerateFrequentCobiddersMultiSheetExcelStream"

	f := excelize.NewFile()

	// Sheet 1: Pairs all-time
	if err := createNamedSheetFrequentCobidders(
		ctx,
		f,
		"Пары (за все время)",
		data.PairsAllTime,
		common.ParticipantCountPairs,
		true,
	); err != nil {
		return nil, fmt.Errorf("%s: failed to create pairs all-time sheet: %w", op, err)
	}

	// Sheet 2: Triples all-time
	if err := createNamedSheetFrequentCobidders(
		ctx,
		f,
		"Тройки (за все время)",
		data.TriplesAllTime,
		common.ParticipantCountTriples,
		false,
	); err != nil {
		return nil, fmt.Errorf("%s: failed to create triples all-time sheet: %w", op, err)
	}

	// Sheet 3: Pairs yearly
	if err := createNamedSheetFrequentCobidders(
		ctx,
		f,
		"Пары (по годам)",
		data.PairsYearly,
		common.ParticipantCountPairs,
		false,
	); err != nil {
		return nil, fmt.Errorf("%s: failed to create pairs yearly sheet: %w", op, err)
	}

	// Sheet 4: Triples yearly
	if err := createNamedSheetFrequentCobidders(
		ctx,
		f,
		"Тройки (по годам)",
		data.TriplesYearly,
		common.ParticipantCountTriples,
		false,
	); err != nil {
		return nil, fmt.Errorf("%s: failed to create triples yearly sheet: %w", op, err)
	}

	// Delete default Sheet1 if it exists
	_ = f.DeleteSheet("Sheet1")

	reader, err := CreatePipeAndWrite(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
}

func createNamedSheetFrequentCobidders(
	ctx context.Context,
	f *excelize.File,
	sheetName string,
	cobidders []analysis.FrequentCobidder,
	participantCount int32,
	isFirst bool,
) error {
	const maxRowsPerSheet = 1048575 // Excel max rows - 1 for header

	headers := buildFrequentCobiddersHeaders(participantCount)

	// Create the sheet
	if isFirst {
		// Rename Sheet1 if it's the first sheet
		if renameErr := f.SetSheetName("Sheet1", sheetName); renameErr != nil {
			// If Sheet1 doesn't exist, create new sheet
			if _, createErr := f.NewSheet(sheetName); createErr != nil {
				return fmt.Errorf("failed to create sheet %s: %w", sheetName, createErr)
			}
		}
	} else {
		if _, createErr := f.NewSheet(sheetName); createErr != nil {
			return fmt.Errorf("failed to create sheet %s: %w", sheetName, createErr)
		}
	}

	total := len(cobidders)
	if total == 0 {
		// Write headers even for empty sheet
		if err := f.SetSheetRow(sheetName, "A1", &headers); err != nil {
			return fmt.Errorf("failed to set headers: %w", err)
		}
		SetColumnWidths(ctx, f, sheetName, headers)
		return nil
	}

	numSheets := (total + maxRowsPerSheet - 1) / maxRowsPerSheet

	for sheetIndex := range numSheets {
		start := sheetIndex * maxRowsPerSheet
		end := min(start+maxRowsPerSheet, total)

		currentSheetName := sheetName
		if sheetIndex > 0 {
			currentSheetName = fmt.Sprintf("%s_%d", sheetName, sheetIndex+1)
			if _, err := f.NewSheet(currentSheetName); err != nil {
				return fmt.Errorf("failed to create sheet: %w", err)
			}
		}

		if err := f.SetSheetRow(currentSheetName, "A1", &headers); err != nil {
			return fmt.Errorf("failed to set headers: %w", err)
		}

		styles, err := createFrequentCobiddersStyles(f)
		if err != nil {
			return err
		}

		for i, cobidder := range cobidders[start:end] {
			rowIndex := i + headerRowOffset
			row := buildFrequentCobidderRow(cobidder, participantCount)
			cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
			if err = f.SetSheetRow(currentSheetName, cell, &row); err != nil {
				return err
			}

			if err = applyFrequentCobidderCellStyles(
				f,
				currentSheetName,
				rowIndex,
				styles,
				participantCount,
			); err != nil {
				return err
			}
		}

		SetColumnWidths(ctx, f, currentSheetName, headers)
	}
	return nil
}

func createSheetFrequentCobidders(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	cobidders []analysis.FrequentCobidder,
	participantCount int32,
) error {
	const maxRowsPerSheet = 1048575 // Excel max rows - 1 for header

	headers := buildFrequentCobiddersHeaders(participantCount)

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
			row := buildFrequentCobidderRow(cobidder, participantCount)
			cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
			if err = f.SetSheetRow(sheetName, cell, &row); err != nil {
				return err
			}

			if err = applyFrequentCobidderCellStyles(
				f,
				sheetName,
				rowIndex,
				styles,
				participantCount,
			); err != nil {
				return err
			}
		}

		SetColumnWidths(ctx, f, sheetName, headers)
	}
	return nil
}

// buildFrequentCobiddersHeaders builds headers based on participant count.
func buildFrequentCobiddersHeaders(participantCount int32) []string {
	headers := []string{
		"ID", "БИН Участника 1", "БИН Участника 2",
	}
	if participantCount >= common.ParticipantCountTriples {
		headers = append(headers, "БИН Участника 3")
	}
	if participantCount >= common.ParticipantCountQuadruples {
		headers = append(headers, "БИН Участника 4")
	}
	headers = append(headers, "Количество совместных тендеров",
		"Всего тендеров участника 1", "Всего тендеров участника 2")
	if participantCount >= common.ParticipantCountTriples {
		headers = append(headers, "Всего тендеров участника 3")
	}
	if participantCount >= common.ParticipantCountQuadruples {
		headers = append(headers, "Всего тендеров участника 4")
	}
	headers = append(headers, "Процент участника 1 %", "Процент участника 2 %")
	if participantCount >= common.ParticipantCountTriples {
		headers = append(headers, "Процент участника 3 %")
	}
	if participantCount >= common.ParticipantCountQuadruples {
		headers = append(headers, "Процент участника 4 %")
	}
	headers = append(headers, "Макс. процент %", "Регион", "Год", "Статус", "Причина")
	return headers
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

func buildFrequentCobidderRow(
	cobidder analysis.FrequentCobidder,
	participantCount int32,
) []interface{} {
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

	// Build row dynamically based on participant count
	row := []interface{}{
		cobidder.ID,
		cobidder.ParticipantBIN1,
		cobidder.ParticipantBIN2,
	}
	if participantCount >= common.ParticipantCountTriples && cobidder.ParticipantBIN3 != nil {
		row = append(row, *cobidder.ParticipantBIN3)
	} else if participantCount >= common.ParticipantCountTriples {
		row = append(row, "")
	}
	if participantCount >= common.ParticipantCountQuadruples && cobidder.ParticipantBIN4 != nil {
		row = append(row, *cobidder.ParticipantBIN4)
	} else if participantCount >= common.ParticipantCountQuadruples {
		row = append(row, "")
	}

	row = append(row,
		cobidder.JointTenderCount,
		cobidder.Participant1Total,
		cobidder.Participant2Total,
	)
	if participantCount >= common.ParticipantCountTriples {
		if cobidder.Participant3Total != nil {
			row = append(row, *cobidder.Participant3Total)
		} else {
			row = append(row, 0)
		}
	}
	if participantCount >= common.ParticipantCountQuadruples {
		if cobidder.Participant4Total != nil {
			row = append(row, *cobidder.Participant4Total)
		} else {
			row = append(row, 0)
		}
	}

	row = append(row,
		fmt.Sprintf("%.2f", cobidder.Participant1Percentage),
		fmt.Sprintf("%.2f", cobidder.Participant2Percentage),
	)
	if participantCount >= common.ParticipantCountTriples {
		if cobidder.Participant3Percentage != nil {
			row = append(row, fmt.Sprintf("%.2f", *cobidder.Participant3Percentage))
		} else {
			row = append(row, "0.00")
		}
	}
	if participantCount >= common.ParticipantCountQuadruples {
		if cobidder.Participant4Percentage != nil {
			row = append(row, fmt.Sprintf("%.2f", *cobidder.Participant4Percentage))
		} else {
			row = append(row, "0.00")
		}
	}

	row = append(row,
		fmt.Sprintf("%.2f", cobidder.MaxPercentage),
		regionName,
		cobidder.Year,
		statusText,
		reason,
	)
	return row
}

// cellStyleRange creates a StyleRange for a single cell.
func cellStyleRange(col rune, row, style int) StyleRange {
	cell := fmt.Sprintf("%c%d", col, row)
	return StyleRange{
		Start: cell,
		End:   cell,
		Style: style,
	}
}

func applyFrequentCobidderCellStyles(
	f *excelize.File, sheet string, rowIndex int,
	styles *frequentCobiddersStyles, participantCount int32,
) error {
	binCount := int(participantCount)
	if binCount < int(common.ParticipantCountPairs) {
		binCount = int(common.ParticipantCountPairs)
	}

	var ranges []StyleRange
	col := 'A'

	// ID + BIN columns (text)
	for range 1 + binCount {
		ranges = append(ranges, cellStyleRange(col, rowIndex, styles.textStyle))
		col++
	}
	// Joint count + Total columns (number)
	for range 1 + binCount {
		ranges = append(ranges, cellStyleRange(col, rowIndex, styles.numberStyle))
		col++
	}
	// Percentage columns + Max% (float)
	for range binCount + 1 {
		ranges = append(ranges, cellStyleRange(col, rowIndex, styles.floatStyle))
		col++
	}
	// Region, Year, Status, Reason
	ranges = append(ranges, cellStyleRange(col, rowIndex, styles.textStyle))
	col++
	ranges = append(ranges, cellStyleRange(col, rowIndex, styles.numberStyle))
	col++
	ranges = append(ranges, cellStyleRange(col, rowIndex, styles.textStyle))
	col++
	ranges = append(ranges, cellStyleRange(col, rowIndex, styles.textStyle))

	return ApplyCellStyles(f, sheet, ranges)
}
