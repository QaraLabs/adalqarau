package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) ClaimNextUnloadRequest(
	ctx context.Context,
	workerID string,
	leaseDuration time.Duration,
	maxAttempts int,
	deadLetterBatchSize int,
	leaseExpiredDiagnostic string,
) (export.Unload, error) {
	const op = "repository.Repository.ClaimNextUnloadRequest"

	leaseToken := uuid.NewString()
	row, err := r.queries.ClaimNextUnloadRequest(ctx, db.ClaimNextUnloadRequestParams{
		StatusCreated:        int32(export.UnloadStatusCreated),
		StatusInProgress:     int32(export.UnloadStatusInProgress),
		StatusFailed:         int32(export.UnloadStatusFailed),
		WorkerID:             workerID,
		LeaseToken:           leaseToken,
		LeaseDurationSeconds: int32(leaseDuration / time.Second),
		MaxAttempts:          int32(maxAttempts),
		DeadLetterBatchSize:  int32(deadLetterBatchSize),
		LeaseExpiredError:    boundUnloadDiagnostic(leaseExpiredDiagnostic),
	})
	if err != nil {
		return export.Unload{}, noPendingWork(op+": claim next unload request", err)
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
		return export.Unload{}, fmt.Errorf("%s: map unload request %d: %w", op, row.ID, err)
	}

	unload.LeaseToken = leaseToken
	return unload, nil
}
