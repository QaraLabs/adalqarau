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

// RecordUnloadPublicationObject records the attempt's final object before it is
// copied, so that an object the row never completed with can be found.
func (r *Store) RecordUnloadPublicationObject(
	ctx context.Context,
	unloadID int64,
	bucket, key, publicationToken, leaseToken string,
) error {
	_, err := r.queries.RecordUnloadPublicationObject(ctx, db.RecordUnloadPublicationObjectParams{
		Bucket: bucket, Key: key, PublicationToken: publicationToken, LeaseToken: leaseToken,
		ID: int32(unloadID), StatusInProgress: int32(export.UnloadStatusInProgress),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		// A cancellation or a newer attempt replaced the lease.
		return fmt.Errorf("record unload publication object: %w", errUnloadLeaseLost)
	}
	if err != nil {
		return fmt.Errorf("record unload publication object: %w", err)
	}
	return nil
}

// ClearUnloadPublicationObject forgets the publication a row completed with. It
// reports false when the row did not complete with it.
func (r *Store) ClearUnloadPublicationObject(ctx context.Context, cleanup export.UnloadPublicationCleanup) (bool, error) {
	return r.clearUnloadPublication(ctx, cleanup, true)
}

// CompleteUnloadPublicationCleanup forgets a publication reconciliation settled:
// the committed object exists, or the uncommitted one is gone.
func (r *Store) CompleteUnloadPublicationCleanup(ctx context.Context, cleanup export.UnloadPublicationCleanup) (bool, error) {
	return r.clearUnloadPublication(ctx, cleanup, false)
}

func (r *Store) clearUnloadPublication(
	ctx context.Context,
	cleanup export.UnloadPublicationCleanup,
	requireCompleted bool,
) (bool, error) {
	_, err := r.queries.ClearUnloadPublicationObject(ctx, db.ClearUnloadPublicationObjectParams{
		ID: int32(cleanup.UnloadID), Key: cleanup.Key, PublicationToken: cleanup.PublicationToken,
		RequireCompleted: requireCompleted, StatusCompleted: int32(export.UnloadStatusCompleted),
	})
	return matched("clear unload publication object", err)
}

func (r *Store) NextUnloadPublicationCleanup(ctx context.Context) (export.UnloadPublicationCleanup, error) {
	row, err := r.queries.NextUnloadPublicationCleanup(ctx, int32(export.UnloadStatusInProgress))
	if err != nil {
		return export.UnloadPublicationCleanup{}, noPendingWork("find unload publication cleanup", err)
	}
	if row.PublicationBucket == nil || row.PublicationKey == nil || row.PublicationToken == nil {
		return export.UnloadPublicationCleanup{}, fmt.Errorf("unload publication cleanup %d is incomplete", row.ID)
	}
	return export.UnloadPublicationCleanup{
		UnloadID: row.ID, Status: export.Status(row.Status), Bucket: *row.PublicationBucket,
		Key: *row.PublicationKey, PublicationToken: *row.PublicationToken, Attempts: row.PublicationCleanupAttempts,
	}, nil
}

// FailUnloadPublicationCleanup records why the publication could not be
// reconciled and when to try again.
func (r *Store) FailUnloadPublicationCleanup(
	ctx context.Context,
	cleanup export.UnloadPublicationCleanup,
	cleanupErr error,
	retryDelay time.Duration,
) (export.UnloadPublicationFailure, error) {
	row, err := r.queries.FailUnloadPublicationCleanup(ctx, db.FailUnloadPublicationCleanupParams{
		ID: int32(cleanup.UnloadID), Key: cleanup.Key, PublicationToken: cleanup.PublicationToken,
		LastError: boundUnloadDiagnostic(cleanupErr.Error()), RetryDelaySeconds: int32(retryDelay / time.Second),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		// The record changed meanwhile; there is nothing left to retry.
		return export.UnloadPublicationFailure{Attempts: cleanup.Attempts + 1, NextRetryAt: time.Now().Add(retryDelay)}, nil
	}
	if err != nil {
		return export.UnloadPublicationFailure{}, fmt.Errorf("fail unload publication cleanup: %w", err)
	}
	if !row.PublicationCleanupRetryNotBefore.Valid {
		return export.UnloadPublicationFailure{}, errors.New("fail unload publication cleanup: next retry is missing")
	}
	return export.UnloadPublicationFailure{
		Attempts: row.PublicationCleanupAttempts, NextRetryAt: row.PublicationCleanupRetryNotBefore.Time,
	}, nil
}
