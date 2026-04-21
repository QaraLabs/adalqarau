package contract

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) InsertContractPayment(
	ctx context.Context,
	contractID int64,
	payment contract.Payment,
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

// InsertContractPaymentTx inserts contract payment within an existing transaction.
func (r *Repository) InsertContractPaymentTx(
	ctx context.Context,
	tx pgx.Tx,
	contractID int64,
	payment contract.Payment,
) error {
	if payment.PayDate == "" || payment.PaySum == 0 {
		return nil
	}

	_, err := tx.Exec(ctx, `
		INSERT INTO contract_payments (contract_id, pay_date, pay_sum)
		VALUES ($1, $2, $3)
		ON CONFLICT (contract_id, pay_date)
		DO UPDATE SET pay_sum = EXCLUDED.pay_sum
	`, contractID, payment.PayDate, payment.PaySum)
	return err
}
