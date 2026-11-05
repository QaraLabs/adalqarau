package exports

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

// RecordUnloadStagingObject records the attempt's staging object before it is
// written, so that whoever outlives the attempt can find it.
func (r *Store) RecordUnloadStagingObject(ctx context.Context, unloadID int64, bucket, key, leaseToken string) error {
	_, err := r.queries.RecordUnloadStagingObject(ctx, db.RecordUnloadStagingObjectParams{
		Bucket: bucket, Key: key, LeaseToken: leaseToken,
		ID: int32(unloadID), StatusInProgress: int32(export.UnloadStatusInProgress),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		// A cancellation or a newer attempt replaced the lease.
		return fmt.Errorf("record unload staging object: %w", errUnloadLeaseLost)
	}
	if err != nil {
		return fmt.Errorf("record unload staging object: %w", err)
	}
	return nil
}

// ClearUnloadStagingObject forgets a staging object that is gone. It reports
// false when the row no longer records this object.
func (r *Store) ClearUnloadStagingObject(ctx context.Context, cleanup export.UnloadStagingCleanup) (bool, error) {
	_, err := r.queries.ClearUnloadStagingObject(ctx, db.ClearUnloadStagingObjectParams{
		ID: int32(cleanup.UnloadID), Key: cleanup.Key, LeaseToken: cleanup.LeaseToken,
	})
	return matched("clear unload staging object", err)
}

func (r *Store) NextUnloadStagingCleanup(ctx context.Context) (export.UnloadStagingCleanup, error) {
	row, err := r.queries.NextUnloadStagingCleanup(ctx, int32(export.UnloadStatusInProgress))
	if err != nil {
		return export.UnloadStagingCleanup{}, noPendingWork("find unload staging cleanup", err)
	}
	if row.StagingBucket == nil || row.StagingKey == nil || row.StagingLeaseToken == nil {
		return export.UnloadStagingCleanup{}, fmt.Errorf("unload staging cleanup %d is incomplete", row.ID)
	}
	return export.UnloadStagingCleanup{
		UnloadID: row.ID, Bucket: *row.StagingBucket, Key: *row.StagingKey, LeaseToken: *row.StagingLeaseToken,
	}, nil
}

// FailUnloadStagingCleanup records why the object could not be deleted and
// when to try again.
func (r *Store) FailUnloadStagingCleanup(
	ctx context.Context,
	cleanup export.UnloadStagingCleanup,
	cleanupErr error,
	retryDelay time.Duration,
) error {
	_, err := r.queries.FailUnloadStagingCleanup(ctx, db.FailUnloadStagingCleanupParams{
		ID: int32(cleanup.UnloadID), Key: cleanup.Key, LeaseToken: cleanup.LeaseToken,
		LastError: boundUnloadDiagnostic(cleanupErr.Error()), RetryDelaySeconds: int32(retryDelay / time.Second),
	})
	if _, matchErr := matched("fail unload staging cleanup", err); matchErr != nil {
		return matchErr
	}
	return nil
}
