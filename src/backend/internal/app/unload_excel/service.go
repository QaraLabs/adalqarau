package unloadexcel

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1/unload_excelv1connect"
	unload_excel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"
)

type unloadService interface {
	CreateUnload(context.Context, export.Unload) (int64, error)
	CancelUnload(context.Context, int64) error
	GetUnloadList(context.Context) ([]export.Unload, error)
	GetUnloadListByLogin(context.Context, string) ([]export.Unload, error)
	GetDownloadURL(context.Context, int64) (string, error)
}

type Implementation struct {
	svc unloadService
}

var _ unload_excelv1connect.UnloadExcelServiceHandler = (*Implementation)(nil)

func NewUnloadExcelServiceServer(svc *unload_excel.Service) *Implementation {
	return &Implementation{svc: svc}
}
