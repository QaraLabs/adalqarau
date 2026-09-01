package unloadexcel

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1/unload_excelv1connect"
)

type unloadService interface {
	CreateUnload(context.Context, export.Unload) (int64, error)
	CancelUnload(context.Context, int64, export.AccessScope) error
	GetUnloadList(context.Context, export.AccessScope) ([]export.Unload, error)
	GetUnloadListByLogin(context.Context, string, export.AccessScope) ([]export.Unload, error)
	GetDownloadURL(context.Context, int64, export.AccessScope) (string, error)
}

type Implementation struct {
	svc unloadService
}

var _ unload_excelv1connect.UnloadExcelServiceHandler = (*Implementation)(nil)

func NewUnloadExcelServiceServer(svc unloadService) *Implementation {
	return &Implementation{svc: svc}
}
