package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) CompleteUnload(ctx context.Context, id int64, bucket, key, workerID, leaseToken string) (bool, error) {
	const op = "repository.Repository.CompleteUnload"

	_, err := r.queries.CompleteUnload(ctx, db.CompleteUnloadParams{
		ID:               int32(id),
		Status:           int32(export.UnloadStatusCompleted),
		Bucket:           bucket,
		Key:              key,
		StatusInProgress: int32(export.UnloadStatusInProgress),
		WorkerID:         workerID,
		LeaseToken:       leaseToken,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return true, nil
}
