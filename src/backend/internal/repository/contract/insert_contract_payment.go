package contract

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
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

	return r.queries.UpsertContractPayment(ctx, db.UpsertContractPaymentParams{
		ContractID: contractID,
		PayDate:    payment.PayDate,
		PaySum:     payment.PaySum,
	})
}

func (r *Repository) InsertContractPaymentTx(
	ctx context.Context,
	tx pgx.Tx,
	contractID int64,
	payment contract.Payment,
) error {
	if payment.PayDate == "" || payment.PaySum == 0 {
		return nil
	}

	return r.queries.WithTx(tx).UpsertContractPayment(ctx, db.UpsertContractPaymentParams{
		ContractID: contractID,
		PayDate:    payment.PayDate,
		PaySum:     payment.PaySum,
	})
}
