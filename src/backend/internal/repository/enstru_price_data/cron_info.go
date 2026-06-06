package enstru_price_data

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
)

const (
	entityTypeEnstruPriceData    = "enstru_price_data"
	entityTypeSyncEnstruRegistry = "sync_enstru_registry"
	entityTypeFillEnstruGaps     = "fill_enstru_gaps"
)

// GetLastProcessedOffset returns the last processed offset for ENSTRU price data collection.
// Deprecated: Use GetLastProcessedID with entity type instead.
func (r *Repository) GetLastProcessedOffset(ctx context.Context) (int64, error) {
	const op = "enstru_price_data.Repository.GetLastProcessedOffset"

	offset, err := r.GetLastProcessedID(ctx, entityTypeEnstruPriceData)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return offset, nil
}

// UpdateLastProcessedOffset saves the last processed offset for ENSTRU price data collection.
// Deprecated: Use UpdateLastProcessedID with entity type instead.
func (r *Repository) UpdateLastProcessedOffset(ctx context.Context, offset int64) error {
	const op = "enstru_price_data.Repository.UpdateLastProcessedOffset"

	if err := r.UpdateLastProcessedID(ctx, entityTypeEnstruPriceData, offset); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// GetLastProcessedID returns the last processed ID for a specific entity type.
func (r *Repository) GetLastProcessedID(ctx context.Context, entityType string) (int64, error) {
	const op = "enstru_price_data.Repository.GetLastProcessedID"

	lastID, err := r.queries.GetLastProcessedID(ctx, entityType)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("%s: get last processed id: %w", op, err)
	}
	if lastID == nil {
		return 0, nil
	}
	return *lastID, nil
}

func (r *Repository) UpdateLastProcessedID(ctx context.Context, entityType string, id int64) error {
	const op = "enstru_price_data.Repository.UpdateLastProcessedID"

	err := r.queries.UpsertLastProcessedID(ctx, db.UpsertLastProcessedIDParams{
		EntityType:      entityType,
		LastProcessedID: &id,
	})
	if err != nil {
		return fmt.Errorf("%s: update last processed id: %w", op, err)
	}
	return nil
}

// GetLastProcessedPlanID returns the last processed contract_plans.id for sync cron.
func (r *Repository) GetLastProcessedPlanID(ctx context.Context) (int64, error) {
	const op = "enstru_price_data.Repository.GetLastProcessedPlanID"

	id, err := r.GetLastProcessedID(ctx, entityTypeSyncEnstruRegistry)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

// UpdateLastProcessedPlanID updates the last processed contract_plans.id for sync cron.
func (r *Repository) UpdateLastProcessedPlanID(ctx context.Context, planID int64) error {
	const op = "enstru_price_data.Repository.UpdateLastProcessedPlanID"

	if err := r.UpdateLastProcessedID(ctx, entityTypeSyncEnstruRegistry, planID); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// GetLastProcessedRegistryID returns the last processed ref_enstru_registry.id for gap fill cron.
func (r *Repository) GetLastProcessedRegistryID(ctx context.Context) (int64, error) {
	const op = "enstru_price_data.Repository.GetLastProcessedRegistryID"

	id, err := r.GetLastProcessedID(ctx, entityTypeFillEnstruGaps)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

// UpdateLastProcessedRegistryID updates the last processed ref_enstru_registry.id for gap fill cron.
func (r *Repository) UpdateLastProcessedRegistryID(ctx context.Context, registryID int64) error {
	const op = "enstru_price_data.Repository.UpdateLastProcessedRegistryID"

	if err := r.UpdateLastProcessedID(ctx, entityTypeFillEnstruGaps, registryID); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
