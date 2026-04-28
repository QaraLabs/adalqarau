package contract

import (
	"context"
	"fmt"

	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

func (r *Repository) GetContractPayments(
	ctx context.Context,
) ([]contractmodel.Payment, int, error) {
	const op = "contract.Repository.GetContractPayments"

	rows, err := r.queries.ListContractPayments(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: execute query: %w", op, err)
	}

	payments := make([]contractmodel.Payment, 0, len(rows))
	for _, row := range rows {
		payments = append(payments, contractmodel.Payment{
			ContractID: row.ContractID,
			PayDate:    row.PayDate,
			PaySum:     row.PaySum,
		})
	}

	return payments, len(payments), nil
}
