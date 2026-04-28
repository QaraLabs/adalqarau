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
	return r.GetLastProcessedID(ctx, entityTypeEnstruPriceData)
}

// UpdateLastProcessedOffset saves the last processed offset for ENSTRU price data collection.
// Deprecated: Use UpdateLastProcessedID with entity type instead.
func (r *Repository) UpdateLastProcessedOffset(ctx context.Context, offset int64) error {
	return r.UpdateLastProcessedID(ctx, entityTypeEnstruPriceData, offset)
}

// GetLastProcessedID returns the last processed ID for a specific entity type.
func (r *Repository) GetLastProcessedID(ctx context.Context, entityType string) (int64, error) {
	lastID, err := r.queries.GetLastProcessedID(ctx, entityType)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("get last processed id: %w", err)
	}
	if lastID == nil {
		return 0, nil
	}
	return *lastID, nil
}

func (r *Repository) UpdateLastProcessedID(ctx context.Context, entityType string, id int64) error {
	err := r.queries.UpsertLastProcessedID(ctx, db.UpsertLastProcessedIDParams{
		EntityType:      entityType,
		LastProcessedID: &id,
	})
	if err != nil {
		return fmt.Errorf("update last processed id: %w", err)
	}
	return nil
}

// GetLastProcessedPlanID returns the last processed contract_plans.id for sync cron.
func (r *Repository) GetLastProcessedPlanID(ctx context.Context) (int64, error) {
	return r.GetLastProcessedID(ctx, entityTypeSyncEnstruRegistry)
}

// UpdateLastProcessedPlanID updates the last processed contract_plans.id for sync cron.
func (r *Repository) UpdateLastProcessedPlanID(ctx context.Context, planID int64) error {
	return r.UpdateLastProcessedID(ctx, entityTypeSyncEnstruRegistry, planID)
}

// GetLastProcessedRegistryID returns the last processed ref_enstru_registry.id for gap fill cron.
func (r *Repository) GetLastProcessedRegistryID(ctx context.Context) (int64, error) {
	return r.GetLastProcessedID(ctx, entityTypeFillEnstruGaps)
}

// UpdateLastProcessedRegistryID updates the last processed ref_enstru_registry.id for gap fill cron.
func (r *Repository) UpdateLastProcessedRegistryID(ctx context.Context, registryID int64) error {
	return r.UpdateLastProcessedID(ctx, entityTypeFillEnstruGaps, registryID)
}
