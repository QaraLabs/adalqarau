package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/models"
	excelize "github.com/xuri/excelize/v2"
	"google.golang.org/appengine/log"
)

// Excel-specific limits and styles.
const (
	maxExcelRows     = 1048576
	headerRowOffset  = 2
	startRowIndex    = 2
	defaultSheetName = "Sheet1"

	// Sheet names.
	sheetContractDiff     = "Индикатор №1"
	sheetCustomerSupplier = "Индикатор №2"
	sheetProblematic      = "Индикатор №3"
	sheetDumpingContracts = "Индикатор №4"
	sheetContracts        = "Договоры"
	sheetPaymentsBase     = "Оплаты"

	// Excel number formats.
	numFmtText     = 49
	numFmtCurrency = 511
	numFmtNumber   = 1
	numFmtFloat    = 2
)

func GenerateAllIndicatorsExcelStream(
	ctx context.Context,
	contractDiffs []models.ContractDiff,
	pairs []models.CustomerSupplierPair,
	problematicContracts []models.ProblematicContract,
	dumpingContracts []models.DumpingContract,
	contracts []models.Contract,
	contractPayments []models.ContractPayment,
) (*io.PipeReader, error) {
	f := excelize.NewFile()
	if err := f.DeleteSheet(defaultSheetName); err != nil {
		return nil, fmt.Errorf("failed to delete default sheet: %w", err)
	}

	if err := createSheetContractDiff(ctx, f, sheetContractDiff, contractDiffs); err != nil {
		return nil, fmt.Errorf("failed to create contract diff sheet: %w", err)
	}
	if err := createSheetCustomerSupplierPairs(ctx, f, sheetCustomerSupplier, pairs); err != nil {
		return nil, fmt.Errorf("failed to create customer supplier pairs sheet: %w", err)
	}
	if err := createSheetProblematicContracts(ctx, f, sheetProblematic, problematicContracts); err != nil {
		return nil, fmt.Errorf("failed to create problematic contracts sheet: %w", err)
	}
	if err := createSheetDumpingContracts(ctx, f, sheetDumpingContracts, dumpingContracts); err != nil {
		return nil, fmt.Errorf("failed to create dumping contracts sheet: %w", err)
	}
	if err := createSheetContracts(ctx, f, sheetContracts, contracts); err != nil {
		return nil, fmt.Errorf("failed to create contracts sheet: %w", err)
	}
	if err := createMultipleSheetsForContractPayments(ctx, f, sheetPaymentsBase, contractPayments); err != nil {
		return nil, fmt.Errorf("failed to create contract payments sheet: %w", err)
	}

	index, err := f.GetSheetIndex(sheetContractDiff)
	if err != nil {
		return nil, fmt.Errorf("failed to get sheet index: %w", err)
	}
	f.SetActiveSheet(index)

	return createPipeAndWrite(f)
}

func createSheetContracts(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	contracts []models.Contract,
) error {
	const maxRowsPerSheet = 1048575 // Excel max rows - 1 for header

	headers := []string{
		"ID", "Номер договора", "Дата создания", "Дата обновления", "Сумма договора", "Фактическая сумма",
		"ID основного договора", "ID родительского договора", "Год", "БИН заказчика", "БИН поставщика", "Адрес заказчика", "Адрес поставщика",
		"Регион ID", "Фактическое торговое наименование",
	}

	total := len(contracts)
	if total == 0 {
		return nil
	}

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

		textStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtText})
		if err != nil {
			return fmt.Errorf("failed to create text style: %w", err)
		}
		currencyStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtCurrency})
		if err != nil {
			return fmt.Errorf("failed to create currency style: %w", err)
		}
		numberStyle, err := f.NewStyle(&excelize.Style{NumFmt: numFmtNumber})
		if err != nil {
			return fmt.Errorf("failed to create number style: %w", err)
		}

		for i, contract := range contracts[start:end] {
			rowIndex := i + headerRowOffset
			row := []any{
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
			cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
			if err = f.SetSheetRow(sheetName, cell, &row); err != nil {
				return err
			}

			if err = f.SetCellStyle(sheetName, fmt.Sprintf("E%d", rowIndex), fmt.Sprintf("F%d", rowIndex), currencyStyle); err != nil {
				return fmt.Errorf("failed to set currency style: %w", err)
			}
			if err = f.SetCellStyle(sheetName, fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("D%d", rowIndex), textStyle); err != nil {
				return fmt.Errorf("failed to set text style: %w", err)
			}
			if err = f.SetCellStyle(sheetName, fmt.Sprintf("J%d", rowIndex), fmt.Sprintf("M%d", rowIndex), textStyle); err != nil {
				return fmt.Errorf("failed to set text style: %w", err)
			}
			if err = f.SetCellStyle(sheetName, fmt.Sprintf("O%d", rowIndex), fmt.Sprintf("O%d", rowIndex), numberStyle); err != nil {
				return fmt.Errorf("failed to set number style: %w", err)
			}
		}

		setColumnWidths(ctx, f, sheetName, headers)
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
	contractPayments []models.ContractPayment,
) error {
	totalRows := len(contractPayments)
	if totalRows == 0 {
		return nil
	}

	rowsPerSheet := maxExcelRows - 1
	numSheets := (totalRows / rowsPerSheet) + 1
	log.Infof(ctx, "Splitting contract payments into %d sheets...\n", numSheets)

	for i := range numSheets {
		startIdx := i * rowsPerSheet
		endIdx := (i + 1) * rowsPerSheet
		if endIdx > totalRows {
			endIdx = totalRows
		}

		sheetName := fmt.Sprintf("%s_%d", baseSheetName, i+1)
		if err := createSheetContractPayments(ctx, f, sheetName, contractPayments[startIdx:endIdx]); err != nil {
			return fmt.Errorf("error creating sheet %s: %w", sheetName, err)
		}
	}
	return nil
}

func createSheetContractPayments(
	ctx context.Context,
	f *excelize.File,
	sheet string,
	contractPayments []models.ContractPayment,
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
		if err = f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("B%d", rowIndex), textStyle); err != nil {
			return fmt.Errorf("failed to set text style: %w", err)
		}
		if err = f.SetCellStyle(sheet, fmt.Sprintf("C%d", rowIndex), fmt.Sprintf("C%d", rowIndex), currencyStyle); err != nil {
			return fmt.Errorf("failed to set currency style: %w", err)
		}
	}

	setColumnWidths(ctx, f, sheet, headers)
	return nil
}
