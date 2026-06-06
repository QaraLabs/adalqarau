package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	"github.com/xuri/excelize/v2"
)

func GenerateMinimalDumpingContractsExcelStream(
	ctx context.Context,
	minimalDumpingContracts []analysis.MinimalDumpingContract,
) (*io.PipeReader, error) {
	const op = "excel.GenerateMinimalDumpingContractsExcelStream"

	// Convert slice of values to slice of pointers for generic function
	pointers := make([]*analysis.MinimalDumpingContract, len(minimalDumpingContracts))
	for i := range minimalDumpingContracts {
		pointers[i] = &minimalDumpingContracts[i]
	}
	reader, err := GenerateDumpingContractsExcelStreamGeneric(ctx, pointers, "Sheet1")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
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
