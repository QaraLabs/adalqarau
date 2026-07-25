package companyindicators

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "company_indicators.Repository.GetLastUpdatedAt"

	updatedAt, err := r.queries.GetLastCompanyIndicatorsUpdatedAt(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		zero := time.Time{}
		return &zero, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if !updatedAt.Valid {
		zero := time.Time{}
		return &zero, nil
	}

	return &updatedAt.Time, nil
}
