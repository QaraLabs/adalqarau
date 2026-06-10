package unloadexcel

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1/unload_excelv1connect"
	unload_excel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"
)

type Implementation struct {
	svc *unload_excel.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ unload_excelv1connect.UnloadExcelServiceHandler = (*Implementation)(nil)

func NewUnloadExcelServiceServer(svc *unload_excel.Service) *Implementation {
	return &Implementation{svc: svc}
}
