package admin

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type ReportStorage interface {
	DeleteFile(ctx context.Context, bucket, key string) error
	GetBucket() string
}

type Service struct {
	queries       *db.Queries
	reportStorage ReportStorage
}

func NewService(queries *db.Queries, reportStorage ...ReportStorage) *Service {
	var storage ReportStorage
	if len(reportStorage) > 0 {
		storage = reportStorage[0]
	}

	return &Service{
		queries:       queries,
		reportStorage: storage,
	}
}
