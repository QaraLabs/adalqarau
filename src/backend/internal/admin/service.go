package admin

import (
	"context"
	"fmt"
	"log/slog"
)

type ReportStorage interface {
	DeleteFile(ctx context.Context, bucket, key string) error
	GetBucket() string
}

type Service struct {
	logger        *slog.Logger
	repository    *Store
	reportStorage ReportStorage
}

type Dependencies struct {
	Logger        *slog.Logger
	Repository    *Store
	ReportStorage ReportStorage
}

func NewService(dependencies Dependencies) (*Service, error) {
	if dependencies.Repository == nil {
		return nil, fmt.Errorf("admin.NewService: repository is required")
	}
	if dependencies.ReportStorage == nil {
		return nil, fmt.Errorf("admin.NewService: report storage is required")
	}
	if dependencies.Logger == nil {
		return nil, fmt.Errorf("admin.NewService: logger is required")
	}
	return &Service{
		logger:        dependencies.Logger,
		repository:    dependencies.Repository,
		reportStorage: dependencies.ReportStorage,
	}, nil
}
