package excel

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"

	"github.com/xuri/excelize/v2"
)

// Excel-specific limits and styles.
const (
	maxExcelRows     = 1048576
	headerRowOffset  = 2
	startRowIndex    = 2
	defaultSheetName = "Sheet1"

	// Sheet names.
	sheetContractDiff           = "Индикатор №1"
	sheetCustomerSupplier       = "Индикатор №2"
	sheetProblematic            = "Индикатор №3"
	sheetDumpingContracts       = "Индикатор №4"
	sheetMinimalDumpingContract = "Индикатор №5"
	sheetContracts              = "Договоры"
	sheetPaymentsBase           = "Оплаты"

	// Excel number formats.
	numFmtText     = 49
	numFmtCurrency = 511
	numFmtNumber   = 1
	numFmtFloat    = 2
)

func GenerateAllIndicatorsExcelStream(
	ctx context.Context,
	contractDiffs []analysis.ContractDiff,
	pairs []analysis.CustomerSupplierPair,
	problematicContracts []analysis.ProblematicContract,
	dumpingContracts []analysis.DumpingContract,
	minimalDumpingContracts []analysis.MinimalDumpingContract,
	contracts []contract.Contract,
	contractPayments []contract.Payment,
) (*io.PipeReader, error) {
	const op = "excel.GenerateAllIndicatorsExcelStream"

	f := excelize.NewFile()
	if err := f.DeleteSheet(defaultSheetName); err != nil {
		return nil, fmt.Errorf("%s: failed to delete default sheet: %w", op, err)
	}

	if err := createSheetContractDiff(ctx, f, sheetContractDiff, contractDiffs); err != nil {
		return nil, fmt.Errorf("%s: failed to create contract diff sheet: %w", op, err)
	}
	if err := createSheetCustomerSupplierPairs(ctx, f, sheetCustomerSupplier, pairs); err != nil {
		return nil, fmt.Errorf("%s: failed to create customer supplier pairs sheet: %w", op, err)
	}
	if err := createSheetProblematicContracts(
		ctx,
		f,
		sheetProblematic,
		problematicContracts,
	); err != nil {
		return nil, fmt.Errorf("%s: failed to create problematic contracts sheet: %w", op, err)
	}
	if err := createSheetDumpingContracts(
		ctx,
		f,
		sheetDumpingContracts,
		dumpingContracts,
	); err != nil {
		return nil, fmt.Errorf("%s: failed to create dumping contracts sheet: %w", op, err)
	}
	if err := createSheetMinimalDumpingContracts(
		ctx,
		f,
		sheetMinimalDumpingContract,
		minimalDumpingContracts,
	); err != nil {
		return nil, fmt.Errorf("%s: failed to create minimal dumping contracts sheet: %w", op, err)
	}
	if err := createSheetContracts(ctx, f, sheetContracts, contracts); err != nil {
		return nil, fmt.Errorf("%s: failed to create contracts sheet: %w", op, err)
	}
	if err := createMultipleSheetsForContractPayments(
		ctx,
		f,
		sheetPaymentsBase,
		contractPayments,
	); err != nil {
		return nil, fmt.Errorf("%s: failed to create contract payments sheet: %w", op, err)
	}

	index, err := f.GetSheetIndex(sheetContractDiff)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to get sheet index: %w", op, err)
	}
	f.SetActiveSheet(index)

	reader, err := CreatePipeAndWrite(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
}

func createSheetContracts(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	contracts []contract.Contract,
) error {
	if len(contracts) == 0 {
		return nil
	}

	headers := getContractHeaders()
	styles, err := createContractStyles(f)
	if err != nil {
		return err
	}

	return createContractSheets(ctx, f, baseSheet, contracts, headers, styles)
}

func getContractHeaders() []string {
	return []string{
		"ID",
		"Номер договора",
		"Дата создания",
		"Дата обновления",
		"Сумма договора",
		"Фактическая сумма",
		"ID основного договора",
		"ID родительского договора",
		"Год",
		"БИН заказчика",
		"БИН поставщика",
		"Адрес заказчика",
		"Адрес поставщика",
		"Регион ID",
		"Фактическое торговое наименование",
	}
}

type contractStyles struct {
	text     int
	currency int
	number   int
}

func createContractStyles(f *excelize.File) (*contractStyles, error) {
	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtText})
	if err != nil {
		return nil, fmt.Errorf("failed to create text style: %w", err)
	}
	currencyStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtCurrency})
	if err != nil {
		return nil, fmt.Errorf("failed to create currency style: %w", err)
	}
	numberStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtNumber})
	if err != nil {
		return nil, fmt.Errorf("failed to create number style: %w", err)
	}

	return &contractStyles{
		text:     textStyle,
		currency: currencyStyle,
		number:   numberStyle,
	}, nil
}

func createContractSheets(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	contracts []contract.Contract,
	headers []string,
	styles *contractStyles,
) error {
	const maxRowsPerSheet = 1048575 // Excel max rows - 1 for header
	total := len(contracts)
	numSheets := (total + maxRowsPerSheet - 1) / maxRowsPerSheet

	for sheetIndex := range numSheets {
		start := sheetIndex * maxRowsPerSheet
		end := min(start+maxRowsPerSheet, total)

		sheetName, err := createOrRenameContractsSheet(f, baseSheet, sheetIndex)
		if err != nil {
			return err
		}

		if err = f.SetSheetRow(sheetName, "A1", &headers); err != nil {
			return fmt.Errorf("failed to set headers: %w", err)
		}

		if err = populateContractData(f, sheetName, contracts[start:end], styles); err != nil {
			return err
		}

		SetColumnWidths(ctx, f, sheetName, headers)
	}
	return nil
}

func populateContractData(
	f *excelize.File,
	sheetName string,
	contracts []contract.Contract,
	styles *contractStyles,
) error {
	for i, c := range contracts {
		rowIndex := i + headerRowOffset
		row := buildContractRow(c)

		cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
		if err := f.SetSheetRow(sheetName, cell, &row); err != nil {
			return err
		}

		if err := applyContractRowStyles(f, sheetName, rowIndex, styles); err != nil {
			return err
		}
	}
	return nil
}

func buildContractRow(contract contract.Contract) []any {
	return []any{
		contract.ID,
		contract.ContractNumberSys,
		contract.CrDate,
		contract.LastUpdateDate,
		contract.ContractSum,
		contract.FaktSum,
		contract.RootID,
		contract.ParentID,
		contract.FinYear,
		contract.CustomerBIN,
		contract.SupplierBIN,
		contract.CustomerLegalAddress,
		contract.SupplierLegalAddress,
		contract.RegionID,
		contract.FaktTradeName,
	}
}

func applyContractRowStyles(
	f *excelize.File,
	sheetName string,
	rowIndex int,
	styles *contractStyles,
) error {
	// Currency style for contract amounts
	if err := f.SetCellStyle(
		sheetName,
		fmt.Sprintf("E%d", rowIndex),
		fmt.Sprintf("F%d", rowIndex),
		styles.currency,
	); err != nil {
		return fmt.Errorf("failed to set currency style: %w", err)
	}
	// Text style for IDs and dates
	if err := f.SetCellStyle(
		sheetName,
		fmt.Sprintf("A%d", rowIndex),
		fmt.Sprintf("D%d", rowIndex),
		styles.text,
	); err != nil {
		return fmt.Errorf("failed to set text style: %w", err)
	}
	// Text style for BINs and addresses
	if err := f.SetCellStyle(
		sheetName,
		fmt.Sprintf("J%d", rowIndex),
		fmt.Sprintf("M%d", rowIndex),
		styles.text,
	); err != nil {
		return fmt.Errorf("failed to set text style: %w", err)
	}
	// Number style for region ID
	if err := f.SetCellStyle(
		sheetName,
		fmt.Sprintf("O%d", rowIndex),
		fmt.Sprintf("O%d", rowIndex),
		styles.number,
	); err != nil {
		return fmt.Errorf("failed to set number style: %w", err)
	}
	return nil
}

func createOrRenameContractsSheet(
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

func createMultipleSheetsForContractPayments(
	ctx context.Context,
	f *excelize.File,
	baseSheetName string,
	contractPayments []contract.Payment,
) error {
	totalRows := len(contractPayments)
	if totalRows == 0 {
		return nil
	}

	rowsPerSheet := maxExcelRows - 1
	numSheets := (totalRows / rowsPerSheet) + 1
	logger.Info(ctx, "Splitting contract payments into sheets",
		slog.Int64("num_sheets", int64(numSheets)),
		slog.Int64("total_rows", int64(totalRows)))

	for i := range numSheets {
		startIdx := i * rowsPerSheet
		endIdx := (i + 1) * rowsPerSheet
		if endIdx > totalRows {
			endIdx = totalRows
		}

		sheetName := fmt.Sprintf("%s_%d", baseSheetName, i+1)
		if err := createSheetContractPayments(
			ctx,
			f,
			sheetName,
			contractPayments[startIdx:endIdx],
		); err != nil {
			return fmt.Errorf("error creating sheet %s: %w", sheetName, err)
		}
	}
	return nil
}

func createSheetContractPayments(
	ctx context.Context,
	f *excelize.File,
	sheet string,
	contractPayments []contract.Payment,
) error {
	headers := []string{"Contract ID", "Дата оплаты", "Сумма оплаты"}
	if _, err := f.NewSheet(sheet); err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}
	if err := f.SetSheetRow(sheet, "A1", &headers); err != nil {
		return fmt.Errorf("failed to set headers: %w", err)
	}

	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtText})
	if err != nil {
		return fmt.Errorf("failed to create text style: %w", err)
	}
	currencyStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtCurrency})
	if err != nil {
		return fmt.Errorf("failed to create currency style: %w", err)
	}

	for rowIndex := startRowIndex; rowIndex < startRowIndex+len(contractPayments); rowIndex++ {
		payment := contractPayments[rowIndex-startRowIndex]
		cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
		row := []interface{}{payment.ContractID, payment.PayDate, payment.PaySum}

		if err = f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}
		if err = f.SetCellStyle(
			sheet,
			fmt.Sprintf("A%d", rowIndex),
			fmt.Sprintf("B%d", rowIndex),
			textStyle,
		); err != nil {
			return fmt.Errorf("failed to set text style: %w", err)
		}
		if err = f.SetCellStyle(
			sheet,
			fmt.Sprintf("C%d", rowIndex),
			fmt.Sprintf("C%d", rowIndex),
			currencyStyle,
		); err != nil {
			return fmt.Errorf("failed to set currency style: %w", err)
		}
	}

	SetColumnWidths(ctx, f, sheet, headers)
	return nil
}
