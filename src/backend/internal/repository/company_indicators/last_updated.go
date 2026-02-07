package company_indicators

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	query := "SELECT MAX(updated_at) FROM analytics_company_indicator_counts"
	var updatedAt *time.Time
	if err := r.pool.QueryRow(ctx, query).Scan(&updatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			zero := time.Time{}
			return &zero, nil
		}
		return nil, err
	}
	return updatedAt, nil
}
