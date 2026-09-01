package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) PublishUnload(
	ctx context.Context,
	id int64,
	bucket, key, workerID, leaseToken string,
	leaseDuration time.Duration,
	publish func(context.Context) error,
) (bool, error) {
	const op = "repository.Repository.PublishUnload"
	tx, err := r.txSource.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("%s: begin: %w", op, err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	queries := r.queriesForTx(tx)
	_, err = queries.LockUnloadForPublication(ctx, db.LockUnloadForPublicationParams{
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
		return false, fmt.Errorf("%s: lock lease: %w", op, err)
	}
	if err = publish(ctx); err != nil {
		return false, fmt.Errorf("%s: publish object: %w", op, err)
	}
	_, err = queries.CompleteUnload(ctx, db.CompleteUnloadParams{
		ID:               int32(id),
		Status:           int32(export.UnloadStatusCompleted),
		Bucket:           bucket,
		Key:              key,
		StatusInProgress: int32(export.UnloadStatusInProgress),
		WorkerID:         workerID,
		LeaseToken:       leaseToken,
	})
	if err != nil {
		return false, fmt.Errorf("%s: complete unload: %w", op, err)
	}
	if err = tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("%s: commit: %w", op, err)
	}
	return true, nil
}
