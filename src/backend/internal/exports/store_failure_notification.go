package exports

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

// ClaimNextUnloadFailureNotification claims the notice a dead-lettered row owes
// its owner, under a lease of its own.
func (r *Store) ClaimNextUnloadFailureNotification(
	ctx context.Context,
	workerID string,
	leaseDuration time.Duration,
	maxAttempts int,
) (export.UnloadCreationNotification, error) {
	leaseToken := uuid.NewString()
	row, err := r.queries.ClaimNextUnloadFailureNotification(ctx, db.ClaimNextUnloadFailureNotificationParams{
		StatusFailed:         int32(export.UnloadStatusFailed),
		MaxAttempts:          int32(maxAttempts),
		LeaseToken:           leaseToken,
		LeaseDurationSeconds: int32(leaseDuration / time.Second),
		WorkerID:             workerID,
	})
	if err != nil {
		return export.UnloadCreationNotification{}, noPendingWork("claim failure notification", err)
	}

	unload, err := unloadFromDB(
		row.ID,
		row.Request,
		row.Status,
		row.Url,
		row.Author,
		row.CreatedAt,
		row.UpdatedAt,
		row.Indicator,
		nil,
		nil,
		pgtype.Timestamptz{},
	)
	if err != nil {
		return export.UnloadCreationNotification{}, fmt.Errorf("decode unload: %w", err)
	}
	return export.UnloadCreationNotification{Unload: unload, LeaseToken: leaseToken}, nil
}

func (r *Store) CompleteUnloadFailureNotification(
	ctx context.Context,
	unloadID int64,
	workerID, leaseToken string,
) (bool, error) {
	_, err := r.queries.CompleteUnloadFailureNotification(ctx, db.CompleteUnloadFailureNotificationParams{
		ID:         int32(unloadID),
		WorkerID:   workerID,
		LeaseToken: leaseToken,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("complete unload failure notification: %w", err)
	}
	return true, nil
}

func (r *Store) FailUnloadFailureNotification(
	ctx context.Context,
	unloadID int64,
	notificationErr error,
	workerID, leaseToken string,
	retryDelay time.Duration,
) (bool, error) {
	_, err := r.queries.FailUnloadFailureNotification(ctx, db.FailUnloadFailureNotificationParams{
		RetryDelaySeconds: int32(retryDelay / time.Second),
		LastError:         boundUnloadDiagnostic(notificationErr.Error()),
		ID:                int32(unloadID),
		WorkerID:          workerID,
		LeaseToken:        leaseToken,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("fail unload failure notification: %w", err)
	}
	return true, nil
}
