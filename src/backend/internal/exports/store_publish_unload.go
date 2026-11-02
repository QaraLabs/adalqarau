package exports

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/jackc/pgx/v5"
)

// PublishUnload copies the object while the lease is live and completes the row
// only if it still is. The copy can take as long as a transfer, so no transaction
// spans it: the server would end one that sits idle that long, and its row lock
// would block the renewal that keeps the lease alive. The fence is the lease.
// Completion is one conditional update, and renewal refuses an expired lease, so
// it cannot succeed after reconciliation could have claimed the row. An object
// copied by a worker that then lost the lease is left to that reconciliation.
func (r *Store) PublishUnload(
	ctx context.Context,
	id int64,
	bucket, key, workerID, leaseToken string,
	leaseDuration time.Duration,
	publish func(context.Context) error,
) (bool, error) {
	_, err := r.queries.CheckUnloadLease(ctx, db.CheckUnloadLeaseParams{
		ID:                   int32(id),
		StatusInProgress:     int32(export.UnloadStatusInProgress),
		WorkerID:             workerID,
		LeaseToken:           leaseToken,
		LeaseDurationSeconds: int32(leaseDuration / time.Second),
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
		ID:                   int32(id),
		Status:               int32(export.UnloadStatusCompleted),
		Bucket:               bucket,
		Key:                  key,
		StatusInProgress:     int32(export.UnloadStatusInProgress),
		WorkerID:             workerID,
		LeaseToken:           leaseToken,
		LeaseDurationSeconds: int32(leaseDuration / time.Second),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("complete unload: %w", err)
	}
	return true, nil
}
