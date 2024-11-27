package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (r *Repository) InsertContractPayment(ctx context.Context, contractID int64, payment models.ContractPayment) error {
	var payDate *string
	if payment.PayDate == "" {
		payDate = nil
	} else {
		payDate = &payment.PayDate
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO contract_payments (contract_id, pay_date)
		VALUES ($1, $2)
		ON CONFLICT (contract_id, pay_date) DO NOTHING
	`, contractID, payDate)
	return err
}
