package excel

import (
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/xuri/excelize/v2"
	"google.golang.org/appengine/log"
)

const maxExcelRows = 1048576

func GenerateAllIndicatorsExcelStream(
	contractDiffs []models.ContractDiff,
	pairs []models.CustomerSupplierPair,
	problematicContracts []models.ProblematicContract,
	contracts []models.Contract,
	contractPayments []models.ContractPayment,
) (*io.PipeReader, error) {
	f := excelize.NewFile()
	err := f.DeleteSheet("Sheet1")
	if err != nil {
		return nil, fmt.Errorf("failed to delete default sheet: %w", err)
	}

	sheetContractDiff := "Индикатор №1"
	sheetCustomerSupplier := "Индикатор №2"
	sheetProblematic := "Индикатор №3"
	sheetContracts := "Договоры"

	if err := createSheetContractDiff(f, sheetContractDiff, contractDiffs); err != nil {
		return nil, fmt.Errorf("failed to create contract diff sheet: %w", err)
	}
	if err := createSheetCustomerSupplierPairs(f, sheetCustomerSupplier, pairs); err != nil {
		return nil, fmt.Errorf("failed to create customer supplier pairs sheet: %w", err)
	}
	if err := createSheetProblematicContracts(f, sheetProblematic, problematicContracts); err != nil {
		return nil, fmt.Errorf("failed to create problematic contracts sheet: %w", err)
	}
	if err := createSheetContracts(f, sheetContracts, contracts); err != nil {
		return nil, fmt.Errorf("failed to create contracts sheet: %w", err)
	}
	if err := createMultipleSheetsForContractPayments(f, "Оплаты", contractPayments); err != nil {
		return nil, fmt.Errorf("failed to create contract payments sheet: %w", err)
	}

	index, err := f.GetSheetIndex(sheetContractDiff)
	if err != nil {
		return nil, fmt.Errorf("failed to get sheet index: %w", err)
	}
	f.SetActiveSheet(index)
	return createPipeAndWrite(f)
}

func createSheetContracts(f *excelize.File, sheet string, contracts []models.Contract) error {
	headers := []string{
		"ID", "Номер договора", "Дата создания", "Дата обновления", "Сумма договора", "Фактическая сумма",
		"ID основного договора", "ID родительского договора", "Год", "БИН заказчика", "БИН поставщика", "Адрес заказчика", "Адрес поставщика",
		"Регион ID", "Фактическое торговое наименование",
	}
	if _, err := f.NewSheet(sheet); err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}
	if err := f.SetSheetRow(sheet, "A1", &headers); err != nil {
		return fmt.Errorf("failed to set headers: %w", err)
	}

	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return fmt.Errorf("failed to create text style: %w", err)
	}
	currencyStyle, err := f.NewStyle(&excelize.Style{NumFmt: 511})
	if err != nil {
		return fmt.Errorf("failed to create currency style: %w", err)
	}
	numberStyle, err := f.NewStyle(&excelize.Style{NumFmt: 1})
	if err != nil {
		return fmt.Errorf("failed to create number style: %w", err)
	}

	for i, contract := range contracts {
		rowIndex := i + 2
		row := []interface{}{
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
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}

		err := f.SetCellStyle(sheet, fmt.Sprintf("E%d", rowIndex), fmt.Sprintf("F%d", rowIndex), currencyStyle)
		if err != nil {
			return fmt.Errorf("failed to set currency style: %w", err)
		}

		err = f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("D%d", rowIndex), textStyle)
		if err != nil {
			return fmt.Errorf("failed to set text style: %w", err)
		}
		err = f.SetCellStyle(sheet, fmt.Sprintf("J%d", rowIndex), fmt.Sprintf("M%d", rowIndex), textStyle)
		if err != nil {
			return fmt.Errorf("failed to set text style: %w", err)
		}

		err = f.SetCellStyle(sheet, fmt.Sprintf("O%d", rowIndex), fmt.Sprintf("O%d", rowIndex), numberStyle)
		if err != nil {
			return fmt.Errorf("failed to set number style: %w", err)
		}
	}

	setColumnWidths(f, sheet, headers)
	return nil
}

func createMultipleSheetsForContractPayments(f *excelize.File, baseSheetName string, contractPayments []models.ContractPayment) error {
	totalRows := len(contractPayments)
	if totalRows == 0 {
		return nil
	}

	numSheets := (totalRows / (maxExcelRows - 1)) + 1
	log.Infof("Splitting contract payments into %d sheets...\n", numSheets)

	for i := 0; i < numSheets; i++ {
		startIdx := i * (maxExcelRows - 1)
		endIdx := (i + 1) * (maxExcelRows - 1)
		if endIdx > totalRows {
			endIdx = totalRows
		}

		sheetName := fmt.Sprintf("%s_%d", baseSheetName, i+1)
		err := createSheetContractPayments(f, sheetName, contractPayments[startIdx:endIdx])
		if err != nil {
			return fmt.Errorf("error creating sheet %s: %w", sheetName, err)
		}
	}
	return nil
}

func createSheetContractPayments(f *excelize.File, sheet string, contractPayments []models.ContractPayment) error {
	headers := []string{"Contract ID", "Дата оплаты", "Сумма оплаты"}
	if _, err := f.NewSheet(sheet); err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}
	if err := f.SetSheetRow(sheet, "A1", &headers); err != nil {
		return fmt.Errorf("failed to set headers: %w", err)
	}

	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return fmt.Errorf("failed to create text style: %w", err)
	}
	currencyStyle, err := f.NewStyle(&excelize.Style{NumFmt: 511})
	if err != nil {
		return fmt.Errorf("failed to create currency style: %w", err)
	}

	rowIndex := 2
	for _, payment := range contractPayments {
		cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
		row := []interface{}{
			payment.ContractID,
			payment.PayDate,
			payment.PaySum,
		}
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}

		err = f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("B%d", rowIndex), textStyle)
		if err != nil {
			return fmt.Errorf("failed to set text style: %w", err)
		}
		err = f.SetCellStyle(sheet, fmt.Sprintf("C%d", rowIndex), fmt.Sprintf("C%d", rowIndex), currencyStyle)
		if err != nil {
			return fmt.Errorf("failed to set currency style: %w", err)
		}
		rowIndex++
	}

	setColumnWidths(f, sheet, headers)
	return nil
}
