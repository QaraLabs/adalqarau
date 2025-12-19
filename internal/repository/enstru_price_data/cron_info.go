package enstru_price_data

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

const entityTypeEnstruPriceData = "enstru_price_data"

// GetLastProcessedOffset returns the last processed offset for ENSTRU price data collection.
func (r *Repository) GetLastProcessedOffset(ctx context.Context) (int64, error) {
	var lastOffset int64
	query := `SELECT last_processed_id FROM cron_info WHERE entity_type = $1`
	err := r.pool.QueryRow(ctx, query, entityTypeEnstruPriceData).Scan(&lastOffset)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("get last processed offset: %w", err)
	}
	return lastOffset, nil
}

// UpdateLastProcessedOffset saves the last processed offset for ENSTRU price data collection.
func (r *Repository) UpdateLastProcessedOffset(ctx context.Context, offset int64) error {
	query := `
		INSERT INTO cron_info (entity_type, last_processed_id)
		VALUES ($1, $2)
		ON CONFLICT (entity_type) DO UPDATE
		SET last_processed_id = $2
	`
	_, err := r.pool.Exec(ctx, query, entityTypeEnstruPriceData, offset)
	if err != nil {
		return fmt.Errorf("update last processed offset: %w", err)
	}
	return nil
}
