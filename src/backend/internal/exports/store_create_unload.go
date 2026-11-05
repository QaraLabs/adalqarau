package exports

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/jackc/pgx/v5"
)

// CreateUnload records a request and schedules its work in one transaction, so
// there is never a request nobody will generate.
func (r *Store) CreateUnload(ctx context.Context, unload export.Unload, schedule Scheduler) (int64, error) {
	if unload.OwnerUserID <= 0 {
		return 0, errors.New("owner user ID is required")
	}

	requestJSON, err := unload.ToRequestJSONB()
	if err != nil {
		return 0, fmt.Errorf("convert to JSONB: %w", err)
	}

	var id int64
	err = r.inTx(ctx, func(queries Queries, tx pgx.Tx) error {
		var insertErr error
		id, insertErr = queries.CreateUnloadRequest(ctx, db.CreateUnloadRequestParams{
			Request:     string(requestJSON),
			Status:      int32(unload.Status),
			Url:         unload.URL,
			Author:      unload.Author,
			Indicator:   int32(unload.Indicator),
			OwnerUserID: &unload.OwnerUserID,
		})
		if insertErr != nil {
			return fmt.Errorf("insert unload request: %w", insertErr)
		}
		if scheduleErr := schedule(ctx, tx, id); scheduleErr != nil {
			return fmt.Errorf("schedule unload request: %w", scheduleErr)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}
