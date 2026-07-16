package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

func (r *Repository) CompleteUnloadCreationNotification(
	ctx context.Context,
	unloadID int64,
	workerID, leaseToken string,
) (bool, error) {
	const op = "repository.Repository.CompleteUnloadCreationNotification"

	_, err := r.queries.CompleteUnloadCreationNotification(
		ctx,
		db.CompleteUnloadCreationNotificationParams{
			ID:         int32(unloadID),
			WorkerID:   workerID,
			LeaseToken: leaseToken,
		},
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return true, nil
}
