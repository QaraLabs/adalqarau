package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/contract"
)

func (r *Repository) InsertContractPayment(
	ctx context.Context,
	contractID int64,
	payment contract.ContractPayment,
) error {
	if payment.PayDate == "" || payment.PaySum == 0 {
		return nil
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO contract_payments (contract_id, pay_date, pay_sum)
		VALUES ($1, $2, $3)
		ON CONFLICT (contract_id, pay_date)
		DO UPDATE SET pay_sum = EXCLUDED.pay_sum
	`, contractID, payment.PayDate, payment.PaySum)
	return err
}
