package syncing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *IngestionStore) GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error) {
	lastSyncTime, err := r.queries.GetLastSyncTime(ctx, entityType)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return time.Now().AddDate(0, 0, -7), nil
		}
		return time.Time{}, fmt.Errorf("get last sync time: %w", err)
	}
	if !lastSyncTime.Valid {
		return time.Now().AddDate(0, 0, -7), nil
	}
	return lastSyncTime.Time, nil
}

func (r *IngestionStore) UpdateLastSyncTime(ctx context.Context, entityType string, syncTime time.Time) error {
	if err := r.queries.UpsertLastSyncTime(ctx, db.UpsertLastSyncTimeParams{
		EntityType:   entityType,
		LastSyncTime: pgtype.Timestamptz{Time: syncTime, Valid: true},
	}); err != nil {
		return fmt.Errorf("update last sync time: %w", err)
	}
	return nil
}
