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

	const query = "SELECT contract_id, pay_date::text, pay_sum FROM contract_payments"

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: execute query: %w", op, err)
	}
	defer rows.Close()

	var payments []contractmodel.Payment
	for rows.Next() {
		var payment contractmodel.Payment
		if err = rows.Scan(&payment.ContractID, &payment.PayDate, &payment.PaySum); err != nil {
			return nil, 0, fmt.Errorf("%s: scan payment row: %w", op, err)
		}
		payments = append(payments, payment)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("%s: rows iteration: %w", op, err)
	}

	return payments, len(payments), nil
}
