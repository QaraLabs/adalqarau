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

func (r *Repository) FailUnload(
	ctx context.Context,
	id int64,
	unloadErr error,
	workerID, leaseToken string,
	maxAttempts int,
	retryDelay time.Duration,
) (export.Status, bool, error) {
	const op = "repository.Repository.FailUnload"

	lastError := boundUnloadDiagnostic(unloadErr.Error())
	status, err := r.queries.FailUnload(ctx, db.FailUnloadParams{
		ID:                int32(id),
		StatusCreated:     int32(export.UnloadStatusCreated),
		StatusFailed:      int32(export.UnloadStatusFailed),
		StatusInProgress:  int32(export.UnloadStatusInProgress),
		WorkerID:          workerID,
		LeaseToken:        leaseToken,
		LastError:         lastError,
		MaxAttempts:       int32(maxAttempts),
		RetryDelaySeconds: int32(retryDelay / time.Second),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return export.UnloadStatusUnknown, false, nil
	}
	if err != nil {
		return export.UnloadStatusUnknown, false, fmt.Errorf("%s: %w", op, err)
	}

	return export.Status(status), true, nil
}
