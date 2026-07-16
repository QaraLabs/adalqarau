package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

func (r *Repository) FailUnloadCreationNotification(
	ctx context.Context,
	unloadID int64,
	notificationErr error,
	workerID, leaseToken string,
	retryDelay time.Duration,
) (bool, error) {
	const op = "repository.Repository.FailUnloadCreationNotification"

	_, err := r.queries.FailUnloadCreationNotification(
		ctx,
		db.FailUnloadCreationNotificationParams{
			RetryDelaySeconds: int32(retryDelay / time.Second),
			LastError:         notificationErr.Error(),
			ID:                int32(unloadID),
			WorkerID:          workerID,
			LeaseToken:        leaseToken,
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
