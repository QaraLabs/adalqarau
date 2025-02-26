package excel

import (
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/xuri/excelize/v2"
)

func GenerateAllIndicatorsExcelStream(
	contractDiffs []models.ContractDiff,
	pairs []models.CustomerSupplierPair,
	problematicContracts []models.ProblematicContract,
) (*io.PipeReader, error) {
	f := excelize.NewFile()

	f.DeleteSheet("Sheet1")

	sheetContractDiff := "Увеличение суммы договора"
	sheetCustomerSupplier := "Анализ интенсивности партнерства"
	sheetProblematic := "Ускоренное согласование оплаты"

	if err := createSheetContractDiff(f, sheetContractDiff, contractDiffs); err != nil {
		return nil, fmt.Errorf("failed to create contract diff sheet: %w", err)
	}
	if err := createSheetCustomerSupplierPairs(f, sheetCustomerSupplier, pairs); err != nil {
		return nil, fmt.Errorf("failed to create customer supplier pairs sheet: %w", err)
	}
	if err := createSheetProblematicContracts(f, sheetProblematic, problematicContracts); err != nil {
		return nil, fmt.Errorf("failed to create problematic contracts sheet: %w", err)
	}

	index, err := f.GetSheetIndex(sheetContractDiff)
	if err != nil {
		return nil, fmt.Errorf("failed to get sheet index: %w", err)
	}
	f.SetActiveSheet(index)
	return createPipeAndWrite(f)
}
