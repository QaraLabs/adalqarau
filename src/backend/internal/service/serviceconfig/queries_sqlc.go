package serviceconfig

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	GetServiceConfigByKey(ctx context.Context, key string) (db.ServiceConfig, error)
	ListServiceConfig(ctx context.Context) ([]db.ServiceConfig, error)
	UpsertServiceConfig(ctx context.Context, arg db.UpsertServiceConfigParams) error
}
