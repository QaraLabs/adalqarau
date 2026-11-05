package exports

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

// ClaimUnload starts an attempt with a fresh lease token. It reports
// export.ErrNoPendingWork when the request is gone or already settled.
func (r *Store) ClaimUnload(ctx context.Context, id int64) (UnloadAttempt, error) {
	leaseToken := uuid.NewString()
	row, err := r.queries.ClaimUnloadRequest(ctx, db.ClaimUnloadRequestParams{
		ID:               int32(id),
		StatusCreated:    int32(export.UnloadStatusCreated),
		StatusInProgress: int32(export.UnloadStatusInProgress),
		LeaseToken:       leaseToken,
	})
	if err != nil {
		return UnloadAttempt{}, noPendingWork("claim unload request", err)
	}

	unload, err := unloadFromDB(
		row.ID, row.Request, row.Status, row.Url, row.Author, row.CreatedAt, row.UpdatedAt, row.Indicator,
		nil, nil, pgtype.Timestamptz{},
	)
	if err != nil {
		return UnloadAttempt{}, fmt.Errorf("map unload request %d: %w", row.ID, err)
	}
	unload.LeaseToken = leaseToken

	attempt := UnloadAttempt{Unload: unload}
	if row.StagingKey != nil && row.StagingBucket != nil && row.StagingLeaseToken != nil {
		attempt.LeftoverStaging = &export.UnloadStagingCleanup{
			UnloadID: row.ID, Bucket: *row.StagingBucket, Key: *row.StagingKey, LeaseToken: *row.StagingLeaseToken,
		}
	}
	if row.PublicationKey != nil && row.PublicationBucket != nil && row.PublicationToken != nil {
		attempt.LeftoverPublication = &export.UnloadPublicationCleanup{
			UnloadID: row.ID, Status: export.Status(row.Status), Bucket: *row.PublicationBucket,
			Key: *row.PublicationKey, PublicationToken: *row.PublicationToken, Attempts: row.PublicationCleanupAttempts,
		}
	}
	return attempt, nil
}
