package excel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	excelize "github.com/xuri/excelize/v2"
)

func GenerateContractDiffExcelStream(
	ctx context.Context,
	contractDiffs []models.ContractDiff,
) (*io.PipeReader, error) {
	f := excelize.NewFile()

	if err := createSheetContractDiff(ctx, f, "Sheet1", contractDiffs); err != nil {
		return nil, err
	}
	return createPipeAndWrite(f)
}

func createSheetContractDiff(
	_ context.Context,
	f *excelize.File,
	baseSheet string,
	contractDiffs []models.ContractDiff,
) error {
	const maxRowsPerSheet = 32000 // по 2 гиперссылки на строку — в пределах лимита
	// Причина: Excel ограничивает максимум 66,530 гиперссылок на лист. Нельзя превышать лимит из-за большого количества записей с двумя гиперссылками на строку (FirstID, LastID).

	headers := []string{
		"ID", "Первый договор", "Финальный договор", "Начальная сумма", "Финальная сумма",
		"Разница суммы контракта в %", "Фактическая начальная сумма", "Фактическая финальная сумма",
		"Фактическая разница суммы в %", "БИН Заказчика", "БИН Исполнителя", "Количество доп. соглашений",
		"Статус", "Причина", "Дата заключения последнего договора", "Все даты заключений договоров",
	}

	styles, err := createContractDiffStyles(f)
	if err != nil {
		return err
	}

	total := len(contractDiffs)
	numSheets := (total + maxRowsPerSheet - 1) / maxRowsPerSheet

	for sheetIndex := range numSheets {
		if err = processSheet(f, baseSheet, sheetIndex, maxRowsPerSheet, total, contractDiffs, headers, styles); err != nil {
			return err
		}
	}

	return nil
}

func processSheet(
	f *excelize.File,
	baseSheet string,
	sheetIndex, maxRowsPerSheet, total int,
	contractDiffs []models.ContractDiff,
	headers []string,
	styles *contractDiffStyles,
) error {
	start := sheetIndex * maxRowsPerSheet
	end := min(start+maxRowsPerSheet, total)

	sheetName, err := createOrRenameSheet(f, baseSheet, sheetIndex)
	if err != nil {
		return err
	}

	if err = setSheetHeaders(f, sheetName, headers); err != nil {
		return err
	}

	if err = populateSheetData(f, sheetName, contractDiffs[start:end], styles); err != nil {
		return err
	}

	setColumnWidths(context.Background(), f, sheetName, headers)
	return nil
}

func createOrRenameSheet(f *excelize.File, baseSheet string, sheetIndex int) (string, error) {
	sheetName := fmt.Sprintf("%s_%d", baseSheet, sheetIndex+1)

	if sheetIndex == 0 {
		// Переименовываем стандартный Sheet1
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

func setSheetHeaders(f *excelize.File, sheetName string, headers []string) error {
	if err := f.SetSheetRow(sheetName, "A1", &headers); err != nil {
		return fmt.Errorf("failed to set headers: %w", err)
	}
	return nil
}

func populateSheetData(
	f *excelize.File,
	sheetName string,
	contractDiffs []models.ContractDiff,
	styles *contractDiffStyles,
) error {
	for i, diff := range contractDiffs {
		rowIndex := i + headerRowOffset

		if err := setRowData(f, sheetName, rowIndex, diff); err != nil {
			return err
		}

		if err := applyContractDiffCellStyles(f, sheetName, rowIndex, styles); err != nil {
			return err
		}

		if err := setContractDiffHyperlinks(f, sheetName, rowIndex, diff); err != nil {
			return err
		}
	}
	return nil
}

func setRowData(f *excelize.File, sheetName string, rowIndex int, diff models.ContractDiff) error {
	row := buildContractDiffRow(diff)
	cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
	if err := f.SetSheetRow(sheetName, cell, &row); err != nil {
		return err
	}
	return nil
}

type contractDiffStyles struct {
	textStyle     int
	numberStyle   int
	currencyStyle int
	floatStyle    int
}

func createContractDiffStyles(f *excelize.File) (*contractDiffStyles, error) {
	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtText})
	if err != nil {
		return nil, fmt.Errorf("failed to create text style: %w", err)
	}
	numberStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtNumber})
	if err != nil {
		return nil, fmt.Errorf("failed to create number style: %w", err)
	}
	currencyStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtCurrency})
	if err != nil {
		return nil, fmt.Errorf("failed to create currency style: %w", err)
	}
	floatStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtFloat})
	if err != nil {
		return nil, fmt.Errorf("failed to create float style: %w", err)
	}

	return &contractDiffStyles{
		textStyle:     textStyle,
		numberStyle:   numberStyle,
		currencyStyle: currencyStyle,
		floatStyle:    floatStyle,
	}, nil
}

func buildContractDiffRow(diff models.ContractDiff) []any {
	var statusText string
	if diff.Status >= 0 && int(diff.Status) <= 4 {
		statusText = diff.Status.String()
	} else {
		statusText = "Не определен"
	}

	lastContractDate := ""
	if diff.LastContractDate != nil {
		lastContractDate = *diff.LastContractDate
	}

	allContractDatesJSON := ""
	if diff.AllContractDates != nil {
		allContractDatesJSON = formatContractDatesAsJSON(*diff.AllContractDates)
	}

	return []any{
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
		lastContractDate,
		allContractDatesJSON,
	}
}

func formatContractDatesAsJSON(allContractDates string) string {
	if allContractDates == "" {
		return "{}"
	}

	contractDatesMap := make(map[string]string)

	pairs := strings.Split(allContractDates, ",")
	for _, pair := range pairs {
		if pair != "" {
			parts := strings.Split(pair, ":")
			const expectedParts = 2
			if len(parts) == expectedParts {
				contractID := parts[0]
				contractDate := parts[1]
				if contractID != "" && contractDate != "" {
					contractDatesMap[contractID] = contractDate
				}
			}
		}
	}

	jsonBytes, err := json.Marshal(contractDatesMap)
	if err != nil {
		return "{}"
	}

	return string(jsonBytes)
}

func applyContractDiffCellStyles(
	f *excelize.File,
	sheet string,
	rowIndex int,
	styles *contractDiffStyles,
) error {
	styleRanges := []StyleRange{
		{fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("C%d", rowIndex), styles.textStyle},
		{fmt.Sprintf("D%d", rowIndex), fmt.Sprintf("E%d", rowIndex), styles.currencyStyle},
		{fmt.Sprintf("F%d", rowIndex), fmt.Sprintf("I%d", rowIndex), styles.floatStyle},
		{fmt.Sprintf("G%d", rowIndex), fmt.Sprintf("H%d", rowIndex), styles.currencyStyle},
		{fmt.Sprintf("J%d", rowIndex), fmt.Sprintf("K%d", rowIndex), styles.textStyle},
		{fmt.Sprintf("L%d", rowIndex), fmt.Sprintf("L%d", rowIndex), styles.numberStyle},
		{fmt.Sprintf("M%d", rowIndex), fmt.Sprintf("P%d", rowIndex), styles.textStyle},
	}

	return applyCellStyles(f, sheet, styleRanges)
}

func setContractDiffHyperlinks(
	f *excelize.File,
	sheet string,
	rowIndex int,
	diff models.ContractDiff,
) error {
	firstIDCell := fmt.Sprintf("B%d", rowIndex)
	firstIDURL := fmt.Sprintf(
		"https://goszakup.gov.kz/ru/egzcontract/cpublic/show/%d",
		diff.FirstID,
	)
	if err := f.SetCellHyperLink(sheet, firstIDCell, firstIDURL, "External"); err != nil {
		return fmt.Errorf("failed to set first ID hyperlink: %w", err)
	}

	lastIDCell := fmt.Sprintf("C%d", rowIndex)
	lastIDURL := fmt.Sprintf("https://goszakup.gov.kz/ru/egzcontract/cpublic/show/%d", diff.LastID)
	if err := f.SetCellHyperLink(sheet, lastIDCell, lastIDURL, "External"); err != nil {
		return fmt.Errorf("failed to set last ID hyperlink: %w", err)
	}

	return nil
}
