package contract

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (r *ContractRepository) InsertContractPayment(ctx context.Context, contractID int64, payment models.ContractPayment) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO contract_payments (contract_id, pay_date)
		VALUES ($1, $2)
		ON CONFLICT (contract_id, pay_date) DO NOTHING
	`, contractID, payment.PayDate)
	return err
}
