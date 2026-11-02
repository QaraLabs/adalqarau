package exports

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Store) ClaimUnloadRequestByID(
	ctx context.Context,
	id int64,
	workerID string,
	leaseDuration time.Duration,
	maxAttempts int,
	leaseExpiredDiagnostic string,
) (export.Unload, error) {
	leaseToken := uuid.NewString()
	row, err := r.queries.ClaimUnloadRequestByID(ctx, db.ClaimUnloadRequestByIDParams{
		ID:                   int32(id),
		StatusCreated:        int32(export.UnloadStatusCreated),
		StatusInProgress:     int32(export.UnloadStatusInProgress),
		StatusFailed:         int32(export.UnloadStatusFailed),
		WorkerID:             workerID,
		LeaseToken:           leaseToken,
		LeaseDurationSeconds: int32(leaseDuration / time.Second),
		MaxAttempts:          int32(maxAttempts),
		LeaseExpiredError:    boundUnloadDiagnostic(leaseExpiredDiagnostic),
	})
	if err != nil {
		return export.Unload{}, fmt.Errorf("claim unload request: %w", err)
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
		return export.Unload{}, fmt.Errorf("map unload request %d: %w", row.ID, err)
	}

	unload.LeaseToken = leaseToken
	return unload, nil
}
