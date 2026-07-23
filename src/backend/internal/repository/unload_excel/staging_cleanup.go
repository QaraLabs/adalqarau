package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) RecordUnloadStagingObject(ctx context.Context, unloadID int64, bucket, key, workerID, leaseToken string) error {
	_, err := r.queries.RecordUnloadStagingObject(ctx, db.RecordUnloadStagingObjectParams{
		Bucket: bucket, Key: key, WorkerID: workerID, LeaseToken: leaseToken,
		ID: int32(unloadID), StatusInProgress: int32(export.UnloadStatusInProgress),
	})
	if err != nil {
		return fmt.Errorf("record unload staging object: %w", err)
	}
	return nil
}

func (r *Repository) ClearUnloadStagingObject(ctx context.Context, unloadID int64, key, workerID, leaseToken string) error {
	_, err := r.queries.ClearUnloadStagingObject(ctx, db.ClearUnloadStagingObjectParams{
		ID: int32(unloadID), Key: key, WorkerID: workerID, LeaseToken: leaseToken,
	})
	if err != nil {
		return fmt.Errorf("clear unload staging object: %w", err)
	}
	return nil
}

func (r *Repository) ClaimNextUnloadStagingCleanup(ctx context.Context, workerID string, staleAfter, leaseDuration time.Duration) (export.UnloadStagingCleanup, error) {
	row, err := r.queries.ClaimNextUnloadStagingCleanup(ctx, db.ClaimNextUnloadStagingCleanupParams{
		WorkerID: workerID, CleanupToken: uuid.NewString(),
		CleanupLeaseSeconds: int32(leaseDuration.Seconds()), StaleAfterSeconds: int32(staleAfter.Seconds()),
		StatusInProgress: int32(export.UnloadStatusInProgress),
	})
	if err != nil {
		return export.UnloadStagingCleanup{}, fmt.Errorf("claim unload staging cleanup: %w", err)
	}
	if row.StagingBucket == nil || row.StagingKey == nil || row.StagingCleanupLeaseToken == nil {
		return export.UnloadStagingCleanup{}, fmt.Errorf("claimed unload staging cleanup is incomplete")
	}
	return export.UnloadStagingCleanup{UnloadID: row.ID, Bucket: *row.StagingBucket, Key: *row.StagingKey, LeaseToken: *row.StagingCleanupLeaseToken}, nil
}

func (r *Repository) CompleteUnloadStagingCleanup(ctx context.Context, cleanup export.UnloadStagingCleanup, workerID string) error {
	_, err := r.queries.CompleteUnloadStagingCleanup(ctx, db.CompleteUnloadStagingCleanupParams{
		ID: int32(cleanup.UnloadID), WorkerID: workerID, CleanupToken: cleanup.LeaseToken,
	})
	if err != nil {
		return fmt.Errorf("complete unload staging cleanup: %w", err)
	}
	return nil
}

func (r *Repository) FailUnloadStagingCleanup(ctx context.Context, cleanup export.UnloadStagingCleanup, workerID string, cleanupErr error, retryDelay time.Duration) error {
	_, err := r.queries.FailUnloadStagingCleanup(ctx, db.FailUnloadStagingCleanupParams{
		ID: int32(cleanup.UnloadID), WorkerID: workerID, CleanupToken: cleanup.LeaseToken,
		LastError: boundUnloadDiagnostic(cleanupErr.Error()), RetryDelaySeconds: int32(retryDelay.Seconds()),
	})
	if err != nil {
		return fmt.Errorf("fail unload staging cleanup: %w", err)
	}
	return nil
}
