package customer_supplier

import (
	"context"
	"fmt"
)

func (r *Repository) GetCompaniesCount(ctx context.Context) (int64, error) {
	const op = "customer_supplier.Repository.GetCompaniesCount"

	count, err := r.queries.CountCompanies(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}
