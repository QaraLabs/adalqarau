package contract

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) GetLastProcessedID(ctx context.Context, entityType string) (int64, error) {
	const op = "contract.Repository.GetLastProcessedID"

	lastID, err := r.queries.GetLastProcessedID(ctx, entityType)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	if lastID == nil {
		return 0, nil
	}
	return *lastID, nil
}

func (r *Repository) GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error) {
	const op = "contract.Repository.GetLastSyncTime"

	lastSyncTime, err := r.queries.GetLastSyncTime(ctx, entityType)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return time.Now().AddDate(0, 0, -7), nil
		}
		return time.Time{}, fmt.Errorf("%s: %w", op, err)
	}
	if !lastSyncTime.Valid {
		return time.Now().AddDate(0, 0, -7), nil
	}
	return lastSyncTime.Time, nil
}

func (r *Repository) UpdateLastSyncTime(
	ctx context.Context,
	entityType string,
	syncTime time.Time,
) error {
	const op = "contract.Repository.UpdateLastSyncTime"

	err := r.queries.UpsertLastSyncTime(ctx, db.UpsertLastSyncTimeParams{
		EntityType: entityType,
		LastSyncTime: pgtype.Timestamptz{
			Time:  syncTime,
			Valid: true,
		},
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) GetAllContractIDs(ctx context.Context) ([]int64, error) {
	const op = "contract.Repository.GetAllContractIDs"

	ids, err := r.queries.ListContractIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return ids, nil
}
