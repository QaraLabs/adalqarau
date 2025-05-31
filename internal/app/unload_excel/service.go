package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
)

type Service interface {
	CreateUnload(ctx context.Context, unload models.Unload) (int64, error)
	GetUnloadListByLogin(ctx context.Context, login string) ([]models.Unload, error)
	GetUnloadList(ctx context.Context) ([]models.Unload, error)
	CancelUnload(ctx context.Context, unloadID int64) error
	GetDownloadURL(ctx context.Context, unloadID int64) (string, error)
}

type Implementation struct {
	pb.UnimplementedUnloadExcelServiceServer
	svc Service
}

func NewUnloadExcelServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
