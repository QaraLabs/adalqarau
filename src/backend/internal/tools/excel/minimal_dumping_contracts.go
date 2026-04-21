package excel

import (
	"context"
	"io"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	"github.com/xuri/excelize/v2"
)

func GenerateMinimalDumpingContractsExcelStream(
	ctx context.Context,
	minimalDumpingContracts []analysis.MinimalDumpingContract,
) (*io.PipeReader, error) {
	// Convert slice of values to slice of pointers for generic function
	pointers := make([]*analysis.MinimalDumpingContract, len(minimalDumpingContracts))
	for i := range minimalDumpingContracts {
		pointers[i] = &minimalDumpingContracts[i]
	}
	return GenerateDumpingContractsExcelStreamGeneric(ctx, pointers, "Sheet1")
}

func createSheetMinimalDumpingContracts(
	ctx context.Context,
	f *excelize.File,
	baseSheet string,
	minimalDumpingContracts []analysis.MinimalDumpingContract,
) error {
	// Convert slice of values to slice of pointers for generic function
	pointers := make([]*analysis.MinimalDumpingContract, len(minimalDumpingContracts))
	for i := range minimalDumpingContracts {
		pointers[i] = &minimalDumpingContracts[i]
	}
	return createSheetDumpingContractsGeneric(ctx, f, baseSheet, pointers, "Sheet1")
}
