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

func (r *Repository) RenewUnloadLease(
	ctx context.Context,
	id int64,
	workerID, leaseToken string,
	leaseDuration time.Duration,
) (bool, error) {
	const op = "repository.Repository.RenewUnloadLease"

	_, err := r.queries.RenewUnloadLease(ctx, db.RenewUnloadLeaseParams{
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
		return false, fmt.Errorf("%s: %w", op, err)
	}
	return true, nil
}
