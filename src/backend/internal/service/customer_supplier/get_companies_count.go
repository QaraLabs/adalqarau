package customersupplier

import (
	"context"
	"fmt"
)

func (r *Service) GetCompaniesCount(ctx context.Context) (int64, error) {
	const op = "customer_supplier.Service.GetCompaniesCount"

	count, err := r.queries.CountCompanies(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}
