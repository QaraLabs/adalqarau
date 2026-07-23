package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) RecordUnloadPublicationObject(
	ctx context.Context,
	unloadID int64,
	bucket, key, publicationToken, workerID, leaseToken string,
) error {
	_, err := r.queries.RecordUnloadPublicationObject(ctx, db.RecordUnloadPublicationObjectParams{
		Bucket: bucket, Key: key, PublicationToken: publicationToken, WorkerID: workerID,
		LeaseToken: leaseToken, ID: int32(unloadID), StatusInProgress: int32(export.UnloadStatusInProgress),
	})
	if err != nil {
		return fmt.Errorf("record unload publication object: %w", err)
	}
	return nil
}

func (r *Repository) ClearUnloadPublicationObject(
	ctx context.Context,
	unloadID int64,
	key, publicationToken, workerID, leaseToken string,
) error {
	_, err := r.queries.ClearUnloadPublicationObject(ctx, db.ClearUnloadPublicationObjectParams{
		ID: int32(unloadID), StatusCompleted: int32(export.UnloadStatusCompleted), Key: key,
		PublicationToken: publicationToken, WorkerID: workerID, LeaseToken: leaseToken,
	})
	if err != nil {
		return fmt.Errorf("clear unload publication object: %w", err)
	}
	return nil
}

func (r *Repository) ClaimNextUnloadPublicationCleanup(
	ctx context.Context,
	workerID string,
	activeLeaseDuration, cleanupLeaseDuration time.Duration,
) (export.UnloadPublicationCleanup, error) {
	row, err := r.queries.ClaimNextUnloadPublicationCleanup(ctx, db.ClaimNextUnloadPublicationCleanupParams{
		WorkerID: workerID, CleanupToken: uuid.NewString(),
		CleanupLeaseSeconds: int32(cleanupLeaseDuration.Seconds()), ActiveLeaseSeconds: int32(activeLeaseDuration.Seconds()),
		StatusInProgress: int32(export.UnloadStatusInProgress), StatusCompleted: int32(export.UnloadStatusCompleted),
	})
	if err != nil {
		return export.UnloadPublicationCleanup{}, fmt.Errorf("claim unload publication cleanup: %w", err)
	}
	if row.PublicationBucket == nil || row.PublicationKey == nil || row.PublicationToken == nil || row.PublicationCleanupLeaseToken == nil {
		return export.UnloadPublicationCleanup{}, fmt.Errorf("claimed unload publication cleanup is incomplete")
	}
	return export.UnloadPublicationCleanup{
		UnloadID: row.ID, Status: export.Status(row.Status), Bucket: *row.PublicationBucket,
		Key: *row.PublicationKey, PublicationToken: *row.PublicationToken, LeaseToken: *row.PublicationCleanupLeaseToken,
		Attempts: row.PublicationCleanupAttempts,
	}, nil
}

func (r *Repository) CompleteUnloadPublicationCleanup(
	ctx context.Context,
	cleanup export.UnloadPublicationCleanup,
	workerID string,
) error {
	_, err := r.queries.CompleteUnloadPublicationCleanup(ctx, db.CompleteUnloadPublicationCleanupParams{
		ID: int32(cleanup.UnloadID), WorkerID: workerID, CleanupToken: cleanup.LeaseToken,
	})
	if err != nil {
		return fmt.Errorf("complete unload publication cleanup: %w", err)
	}
	return nil
}

func (r *Repository) FailUnloadPublicationCleanup(
	ctx context.Context,
	cleanup export.UnloadPublicationCleanup,
	workerID string,
	cleanupErr error,
	retryDelay time.Duration,
) (export.UnloadPublicationFailure, error) {
	row, err := r.queries.FailUnloadPublicationCleanup(ctx, db.FailUnloadPublicationCleanupParams{
		ID: int32(cleanup.UnloadID), WorkerID: workerID, CleanupToken: cleanup.LeaseToken,
		LastError: boundUnloadDiagnostic(cleanupErr.Error()), RetryDelaySeconds: int32(retryDelay.Seconds()),
	})
	if err != nil {
		return export.UnloadPublicationFailure{}, fmt.Errorf("fail unload publication cleanup: %w", err)
	}
	if !row.PublicationCleanupRetryNotBefore.Valid {
		return export.UnloadPublicationFailure{}, fmt.Errorf("fail unload publication cleanup: next retry is missing")
	}
	return export.UnloadPublicationFailure{
		Attempts: row.PublicationCleanupAttempts, NextRetryAt: row.PublicationCleanupRetryNotBefore.Time,
	}, nil
}
