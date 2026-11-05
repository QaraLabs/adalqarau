package exports

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

// GetUnloadCreationNotification returns a request whose creation was not
// announced yet, or export.ErrNoPendingWork.
func (r *Store) GetUnloadCreationNotification(ctx context.Context, id int64) (export.Unload, error) {
	row, err := r.queries.GetUnloadCreationNotification(ctx, int32(id))
	if err != nil {
		return export.Unload{}, noPendingWork("get unload creation notification", err)
	}
	return unloadFromDB(
		row.ID, row.Request, row.Status, row.Url, row.Author, row.CreatedAt, row.UpdatedAt, row.Indicator,
		nil, nil, pgtype.Timestamptz{},
	)
}

func (r *Store) CompleteUnloadCreationNotification(ctx context.Context, id int64) error {
	if _, err := r.queries.CompleteUnloadCreationNotification(ctx, int32(id)); err != nil {
		return fmt.Errorf("complete unload creation notification: %w", err)
	}
	return nil
}

// GetUnloadFailureNotification returns a failed request whose author was not
// told yet, or export.ErrNoPendingWork.
func (r *Store) GetUnloadFailureNotification(ctx context.Context, id int64) (export.Unload, error) {
	row, err := r.queries.GetUnloadFailureNotification(ctx, db.GetUnloadFailureNotificationParams{
		ID: int32(id), StatusFailed: int32(export.UnloadStatusFailed),
	})
	if err != nil {
		return export.Unload{}, noPendingWork("get unload failure notification", err)
	}
	return unloadFromDB(
		row.ID, row.Request, row.Status, row.Url, row.Author, row.CreatedAt, row.UpdatedAt, row.Indicator,
		nil, nil, pgtype.Timestamptz{},
	)
}

func (r *Store) CompleteUnloadFailureNotification(ctx context.Context, id int64) error {
	if _, err := r.queries.CompleteUnloadFailureNotification(ctx, int32(id)); err != nil {
		return fmt.Errorf("complete unload failure notification: %w", err)
	}
	return nil
}
