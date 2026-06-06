package contract

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) InsertContractPayment(
	ctx context.Context,
	contractID int64,
	payment contract.Payment,
) error {
	const op = "contract.Repository.InsertContractPayment"

	if payment.PayDate == "" || payment.PaySum == 0 {
		return nil
	}

	err := r.queries.UpsertContractPayment(ctx, db.UpsertContractPaymentParams{
		ContractID: contractID,
		PayDate:    payment.PayDate,
		PaySum:     payment.PaySum,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) InsertContractPaymentTx(
	ctx context.Context,
	tx pgx.Tx,
	contractID int64,
	payment contract.Payment,
) error {
	const op = "contract.Repository.InsertContractPaymentTx"

	if payment.PayDate == "" || payment.PaySum == 0 {
		return nil
	}

	err := r.queries.WithTx(tx).UpsertContractPayment(ctx, db.UpsertContractPaymentParams{
		ContractID: contractID,
		PayDate:    payment.PayDate,
		PaySum:     payment.PaySum,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
