package exports

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Store) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	if unload.OwnerUserID <= 0 {
		return 0, errors.New("owner user ID is required")
	}

	requestJSON, err := unload.ToRequestJSONB()
	if err != nil {
		return 0, fmt.Errorf("convert to JSONB: %w", err)
	}

	tx, err := r.txSource.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queries := r.queriesForTx(tx)

	id, err := queries.CreateUnloadRequest(ctx, db.CreateUnloadRequestParams{
		Request:     string(requestJSON),
		Status:      int32(unload.Status),
		Url:         unload.URL,
		Author:      unload.Author,
		Indicator:   int32(unload.Indicator),
		OwnerUserID: &unload.OwnerUserID,
	})
	if err != nil {
		return 0, fmt.Errorf("insert unload request: %w", err)
	}

	if err = queries.NotifyUnloadCreated(ctx, db.NotifyUnloadCreatedParams{
		Channel: UnloadCreatedNotifyChannel,
		Payload: strconv.FormatInt(id, 10),
	}); err != nil {
		return 0, fmt.Errorf("notify unload request: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit transaction: %w", err)
	}

	return id, nil
}
