package company_indicators

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "company_indicators.Repository.GetLastUpdatedAt"

	query := "SELECT updated_at FROM analytics_company_indicator_counts WHERE updated_at IS NOT NULL ORDER BY updated_at DESC LIMIT 1"
	var updatedAt *time.Time
	if err := r.pool.QueryRow(ctx, query).Scan(&updatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			zero := time.Time{}
			return &zero, nil
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return updatedAt, nil
}
