package unloadexcel

import (
	"context"
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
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
	logger *slog.Logger
	svc    unloadService
}

var _ unload_excelv1connect.UnloadExcelServiceHandler = (*Implementation)(nil)

func NewUnloadExcelServiceServer(logger *slog.Logger, svc unloadService) *Implementation {
	return &Implementation{logger: logging.Required(logger), svc: svc}
}
