package excel

import (
	"context"

	"github.com/xuri/excelize/v2"
)

func newWorkbook(ctx context.Context) *excelize.File {
	if session, ok := spoolSessionFromContext(ctx); ok {
		return excelize.NewFile(excelize.Options{TmpDir: session.reservation.directory})
	}
	return excelize.NewFile()
}
