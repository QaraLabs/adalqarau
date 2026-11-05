package admin

import (
	"context"
	"errors"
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
	jobs          JobControl
}

type Dependencies struct {
	Logger        *slog.Logger
	Repository    *Store
	ReportStorage ReportStorage
	Jobs          JobControl
}

func NewService(dependencies Dependencies) (*Service, error) {
	if dependencies.Repository == nil {
		return nil, errors.New("new service: repository is required")
	}
	if dependencies.ReportStorage == nil {
		return nil, errors.New("new service: report storage is required")
	}
	if dependencies.Jobs == nil {
		return nil, errors.New("new service: job control is required")
	}
	if dependencies.Logger == nil {
		return nil, errors.New("new service: logger is required")
	}
	return &Service{
		logger:        dependencies.Logger,
		repository:    dependencies.Repository,
		reportStorage: dependencies.ReportStorage,
		jobs:          dependencies.Jobs,
	}, nil
}
