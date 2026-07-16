package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

func (r *Repository) TrackE2EObject(
	ctx context.Context,
	runID string,
	bucket string,
	objectKey string,
) error {
	parsed, err := uuid.Parse(runID)
	if err != nil {
		return fmt.Errorf("track e2e unload object: invalid run ID")
	}
	rows, err := r.queries.TrackE2ETestObject(ctx, db.TrackE2ETestObjectParams{
		RunID:        pgtype.UUID{Bytes: [16]byte(parsed), Valid: true},
		Bucket:       bucket,
		ObjectKey:    objectKey,
		ResourceKind: "unload",
	})
	if err != nil {
		return fmt.Errorf("track e2e unload object: %w", err)
	}
	if rows != 1 {
		return fmt.Errorf("track e2e unload object: run is no longer active")
	}
	return nil
}

func (r *Repository) MarkE2EObjectUploaded(
	ctx context.Context,
	runID string,
	bucket string,
	objectKey string,
) error {
	parsed, err := uuid.Parse(runID)
	if err != nil {
		return fmt.Errorf("finalize e2e unload object: invalid run ID")
	}
	rows, err := r.queries.MarkE2ETestObjectUploaded(
		ctx,
		db.MarkE2ETestObjectUploadedParams{
			RunID:     pgtype.UUID{Bytes: [16]byte(parsed), Valid: true},
			Bucket:    bucket,
			ObjectKey: objectKey,
		},
	)
	if err != nil {
		return fmt.Errorf("finalize e2e unload object: %w", err)
	}
	if rows != 1 {
		return fmt.Errorf("finalize e2e unload object: reservation is missing")
	}
	return nil
}
