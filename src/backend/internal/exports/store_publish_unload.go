package exports

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/jackc/pgx/v5"
)

// PublishUnload copies the object while the attempt holds the row and completes
// the row only if it still does. The copy can take as long as a transfer, so no
// transaction spans it: the server would end one that sits idle that long. The
// fence is the lease token: completion is one conditional update, and a newer
// attempt or a cancellation replaces or clears the token. An object copied by an
// attempt that was fenced out meanwhile is left to reconciliation.
func (r *Store) PublishUnload(
	ctx context.Context,
	id int64,
	bucket, key, leaseToken string,
	publish func(context.Context) error,
) (bool, error) {
	_, err := r.queries.CheckUnloadLease(ctx, db.CheckUnloadLeaseParams{
		ID:               int32(id),
		StatusInProgress: int32(export.UnloadStatusInProgress),
		LeaseToken:       leaseToken,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check lease: %w", err)
	}
	if err = publish(ctx); err != nil {
		return false, fmt.Errorf("publish object: %w", err)
	}
	_, err = r.queries.CompleteUnload(ctx, db.CompleteUnloadParams{
		ID:               int32(id),
		Status:           int32(export.UnloadStatusCompleted),
		Bucket:           bucket,
		Key:              key,
		StatusInProgress: int32(export.UnloadStatusInProgress),
		LeaseToken:       leaseToken,
	})
	return matched("complete unload", err)
}
