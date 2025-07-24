package excel

import (
	"context"
	"io"

	"github.com/DACA-Project/daca-api/internal/models"
	excelize "github.com/xuri/excelize/v2"
)

func GenerateDumpingContractsExcelStream(
	ctx context.Context,
	dumpingContracts []models.DumpingContract,
) (*io.PipeReader, error) {
	// Convert slice of values to slice of pointers for generic function
	pointers := make([]*models.DumpingContract, len(dumpingContracts))
	for i := range dumpingContracts {
		pointers[i] = &dumpingContracts[i]
	}
	return GenerateDumpingContractsExcelStreamGeneric(ctx, pointers, "Sheet1")
}

func createSheetDumpingContracts(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	dumpingContracts []models.DumpingContract,
) error {
	// Convert slice of values to slice of pointers for generic function
	pointers := make([]*models.DumpingContract, len(dumpingContracts))
	for i := range dumpingContracts {
		pointers[i] = &dumpingContracts[i]
	}
	return createSheetDumpingContractsGeneric(ctx, f, baseSheet, pointers, "Sheet1")
}
