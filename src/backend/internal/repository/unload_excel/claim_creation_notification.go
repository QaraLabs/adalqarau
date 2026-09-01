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

func (r *Repository) ClaimNextUnloadCreationNotification(
	ctx context.Context,
	workerID string,
	leaseDuration time.Duration,
) (export.UnloadCreationNotification, error) {
	const op = "repository.Repository.ClaimNextUnloadCreationNotification"

	leaseToken := uuid.NewString()
	row, err := r.queries.ClaimNextUnloadCreationNotification(
		ctx,
		db.ClaimNextUnloadCreationNotificationParams{
			LeaseToken:           leaseToken,
			LeaseDurationSeconds: int32(leaseDuration / time.Second),
			WorkerID:             workerID,
		},
	)
	if err != nil {
		return export.UnloadCreationNotification{}, noPendingWork(op, err)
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
		return export.UnloadCreationNotification{}, fmt.Errorf("%s: decode unload: %w", op, err)
	}

	return export.UnloadCreationNotification{
		Unload:     unload,
		LeaseToken: leaseToken,
	}, nil
}
