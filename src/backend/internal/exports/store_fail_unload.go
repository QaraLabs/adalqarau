package exports

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

// FailUnload ends the attempt holding leaseToken. A final failure fails the
// request and schedules its author's notice in the same transaction; any other
// puts it back to wait for River's next attempt. It reports false when the
// attempt no longer held the row.
func (r *Store) FailUnload(
	ctx context.Context,
	id int64,
	leaseToken string,
	unloadErr error,
	final bool,
	notify Scheduler,
) (bool, error) {
	var changed bool
	err := r.inTx(ctx, func(queries Queries, tx pgx.Tx) error {
		_, failErr := queries.FailUnload(ctx, db.FailUnloadParams{
			ID:               int32(id),
			LeaseToken:       leaseToken,
			LastError:        boundUnloadDiagnostic(unloadErr.Error()),
			Final:            final,
			StatusCreated:    int32(export.UnloadStatusCreated),
			StatusFailed:     int32(export.UnloadStatusFailed),
			StatusInProgress: int32(export.UnloadStatusInProgress),
		})
		var matchErr error
		changed, matchErr = matched("fail unload", failErr)
		if matchErr != nil || !changed || !final {
			return matchErr
		}
		if notifyErr := notify(ctx, tx, id); notifyErr != nil {
			return fmt.Errorf("schedule unload failure notification: %w", notifyErr)
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	return changed, nil
}

// FailAbandonedUnloads fails every request whose attempt started longer than
// abandonedAfter ago and schedules each author's notice with it.
func (r *Store) FailAbandonedUnloads(
	ctx context.Context,
	abandonedAfter time.Duration,
	diagnostic string,
	notify Scheduler,
) ([]int64, error) {
	var ids []int64
	err := r.inTx(ctx, func(queries Queries, tx pgx.Tx) error {
		var failErr error
		ids, failErr = queries.FailAbandonedUnloads(ctx, db.FailAbandonedUnloadsParams{
			StatusFailed:          int32(export.UnloadStatusFailed),
			StatusInProgress:      int32(export.UnloadStatusInProgress),
			LastError:             boundUnloadDiagnostic(diagnostic),
			AbandonedAfterSeconds: int32(abandonedAfter / time.Second),
		})
		if failErr != nil {
			return fmt.Errorf("fail abandoned unloads: %w", failErr)
		}
		for _, id := range ids {
			if notifyErr := notify(ctx, tx, id); notifyErr != nil {
				return fmt.Errorf("schedule unload failure notification: %w", notifyErr)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}
