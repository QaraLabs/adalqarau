package contract_fragmentation

import (
	"context"
	"fmt"
)

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "contract_fragmentation.Repository.GetAvailableYears"

	years, err := r.queries.GetAvailableYearsContractFragmentation(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return years, nil
}

func (r *Repository) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	const op = "contract_fragmentation.Repository.GetAvailableFaktTradeMethods"

	methods, err := r.queries.GetAvailableTradeMethodsContractFragmentation(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return methods, nil
}
