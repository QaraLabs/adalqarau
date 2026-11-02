package syncing

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type IngestionQueries interface {
	BumpIngestionGeneration(ctx context.Context) error
	GetLastSyncTime(ctx context.Context, entityType string) (pgtype.Timestamptz, error)
	ListRegions(ctx context.Context) ([]db.Region, error)
	UpsertLastSyncTime(ctx context.Context, arg db.UpsertLastSyncTimeParams) error
}
