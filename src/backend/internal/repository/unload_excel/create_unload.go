package repository

import (
	"context"
	"fmt"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	const op = "repository.Repository.CreateUnload"
	if unload.OwnerUserID <= 0 {
		return 0, fmt.Errorf("%s: owner user ID is required", op)
	}

	requestJSON, err := unload.ToRequestJSONB()
	if err != nil {
		return 0, fmt.Errorf("%s: convert to JSONB: %w", op, err)
	}

	tx, err := r.txSource.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: begin transaction: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queries := r.queriesForTx(tx)
	var createdByUserID *int32
	if unload.CreatedByUserID > 0 {
		createdByUserID = &unload.CreatedByUserID
	}
	var e2eRunID pgtype.UUID
	if unload.E2ERunID != "" {
		parsedRunID, parseErr := uuid.Parse(unload.E2ERunID)
		if parseErr != nil || createdByUserID == nil {
			return 0, fmt.Errorf("%s: invalid e2e provenance", op)
		}
		e2eRunID = pgtype.UUID{Bytes: [16]byte(parsedRunID), Valid: true}
	}
	id, err := queries.CreateUnloadRequest(ctx, db.CreateUnloadRequestParams{
		Request:     string(requestJSON),
		Status:      int32(unload.Status),
		Url:         unload.URL,
		Author:      unload.Author,
		Indicator:   int32(unload.Indicator),
		OwnerUserID: &unload.OwnerUserID,
		E2eActorID:  createdByUserID,
		E2eRunID:    e2eRunID,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: insert unload request: %w", op, err)
	}

	if err = queries.NotifyUnloadCreated(ctx, db.NotifyUnloadCreatedParams{
		Channel: UnloadCreatedNotifyChannel,
		Payload: strconv.FormatInt(id, 10),
	}); err != nil {
		return 0, fmt.Errorf("%s: notify unload request: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("%s: commit transaction: %w", op, err)
	}

	return id, nil
}
