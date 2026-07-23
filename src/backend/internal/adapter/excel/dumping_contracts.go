package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
)

func GenerateDumpingContractsExcelStream(
	ctx context.Context,
	dumpingContracts []analysis.DumpingContract,
) (*io.PipeReader, error) {
	const op = "excel.GenerateDumpingContractsExcelStream"

	// Convert slice of values to slice of pointers for generic function
	pointers := make([]*analysis.DumpingContract, len(dumpingContracts))
	for i := range dumpingContracts {
		pointers[i] = &dumpingContracts[i]
	}
	reader, err := GenerateDumpingContractsExcelStreamGeneric(ctx, pointers, "Sheet1")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reader, nil
}
