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
	participantCount int32,
) (*io.PipeReader, error) {
	f := excelize.NewFile()
	if err := createSheetFrequentCobidders(ctx, f, "Sheet1", cobidders, participantCount); err != nil {
		return nil, err
	}
	return CreatePipeAndWrite(f)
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

			if err = applyFrequentCobidderCellStyles(f, sheetName, rowIndex, styles, participantCount); err != nil {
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

//
//nolint:gocognit // Dynamic row building based on participant count requires conditional logic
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

func applyFrequentCobidderCellStyles(
	f *excelize.File,
	sheet string,
	rowIndex int,
	styles *frequentCobiddersStyles,
	participantCount int32,
) error {
	// Build style ranges dynamically based on participant count
	// Column layout for 2 participants: A(ID), B(BIN1), C(BIN2), D(Joint), E(T1), F(T2), G(%1), H(%2), I(Max%), J(Reg), K(Year), L(Stat), M(Reason)
	// Column layout for 3 participants: A(ID), B(BIN1), C(BIN2), D(BIN3), E(Joint), F(T1), G(T2), H(T3), I(%1), J(%2), K(%3), L(Max%), M(Reg), N(Year), O(Stat), P(Reason)
	// Column layout for 4 participants: A(ID), B(BIN1), C(BIN2), D(BIN3), E(BIN4), F(Joint), G(T1), H(T2), I(T3), J(T4), K(%1), L(%2), M(%3), N(%4), O(Max%), P(Reg), Q(Year), R(Stat), S(Reason)

	var styleRanges []StyleRange
	col := 'A'

	// ID column
	styleRanges = append(
		styleRanges,
		StyleRange{
			fmt.Sprintf("%c%d", col, rowIndex),
			fmt.Sprintf("%c%d", col, rowIndex),
			styles.textStyle,
		},
	)
	col++

	// BIN columns (2 + additional)
	binCount := 2
	if participantCount >= common.ParticipantCountTriples {
		binCount = 3
	}
	if participantCount >= common.ParticipantCountQuadruples {
		binCount = 4
	}
	for range binCount {
		styleRanges = append(
			styleRanges,
			StyleRange{
				fmt.Sprintf("%c%d", col, rowIndex),
				fmt.Sprintf("%c%d", col, rowIndex),
				styles.textStyle,
			},
		)
		col++
	}

	// Joint tender count
	styleRanges = append(
		styleRanges,
		StyleRange{
			fmt.Sprintf("%c%d", col, rowIndex),
			fmt.Sprintf("%c%d", col, rowIndex),
			styles.numberStyle,
		},
	)
	col++

	// Total columns (2 + additional)
	for range binCount {
		styleRanges = append(
			styleRanges,
			StyleRange{
				fmt.Sprintf("%c%d", col, rowIndex),
				fmt.Sprintf("%c%d", col, rowIndex),
				styles.numberStyle,
			},
		)
		col++
	}

	// Percentage columns (2 + additional)
	for range binCount {
		styleRanges = append(
			styleRanges,
			StyleRange{
				fmt.Sprintf("%c%d", col, rowIndex),
				fmt.Sprintf("%c%d", col, rowIndex),
				styles.floatStyle,
			},
		)
		col++
	}

	// Max percentage
	styleRanges = append(
		styleRanges,
		StyleRange{
			fmt.Sprintf("%c%d", col, rowIndex),
			fmt.Sprintf("%c%d", col, rowIndex),
			styles.floatStyle,
		},
	)
	col++

	// Region (text)
	styleRanges = append(
		styleRanges,
		StyleRange{
			fmt.Sprintf("%c%d", col, rowIndex),
			fmt.Sprintf("%c%d", col, rowIndex),
			styles.textStyle,
		},
	)
	col++

	// Year
	styleRanges = append(
		styleRanges,
		StyleRange{
			fmt.Sprintf("%c%d", col, rowIndex),
			fmt.Sprintf("%c%d", col, rowIndex),
			styles.numberStyle,
		},
	)
	col++

	// Status (text)
	styleRanges = append(
		styleRanges,
		StyleRange{
			fmt.Sprintf("%c%d", col, rowIndex),
			fmt.Sprintf("%c%d", col, rowIndex),
			styles.textStyle,
		},
	)
	col++

	// Reason (text)
	styleRanges = append(
		styleRanges,
		StyleRange{
			fmt.Sprintf("%c%d", col, rowIndex),
			fmt.Sprintf("%c%d", col, rowIndex),
			styles.textStyle,
		},
	)

	return ApplyCellStyles(f, sheet, styleRanges)
}
