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

func (r *Repository) ClaimUnloadRequestByID(
	ctx context.Context,
	id int64,
	workerID string,
	leaseDuration time.Duration,
	maxAttempts int,
	leaseExpiredDiagnostic string,
) (export.Unload, error) {
	const op = "repository.Repository.ClaimUnloadRequestByID"

	leaseToken := uuid.NewString()
	row, err := r.queries.ClaimUnloadRequestByID(ctx, db.ClaimUnloadRequestByIDParams{
		ID:                   int32(id),
		StatusCreated:        int32(export.UnloadStatusCreated),
		StatusInProgress:     int32(export.UnloadStatusInProgress),
		WorkerID:             workerID,
		LeaseToken:           leaseToken,
		LeaseDurationSeconds: int32(leaseDuration / time.Second),
		MaxAttempts:          int32(maxAttempts),
		LeaseExpiredError:    boundUnloadDiagnostic(leaseExpiredDiagnostic),
	})
	if err != nil {
		return export.Unload{}, fmt.Errorf("%s: claim unload request: %w", op, err)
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
