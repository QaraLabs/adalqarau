package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Service struct {
	repo Repository
}

type Repository interface {
	CreateUnload(ctx context.Context, unload models.Unload) (int64, error)
	GetUnloadList(ctx context.Context) ([]models.Unload, error)
	GetUnloadListByLogin(ctx context.Context, login string) ([]models.Unload, error)
	GetDownloadURL(ctx context.Context, unloadId int64) (string, error)
	CancelUnload(ctx context.Context, unloadId int64) error
}

func NewUnloadExcelService(repo Repository) *Service {
	return &Service{repo: repo}
}
