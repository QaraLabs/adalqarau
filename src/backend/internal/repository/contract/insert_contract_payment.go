package contract

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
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

func (r *Repository) InsertContractPaymentsTx(
	ctx context.Context,
	tx pgx.Tx,
	contracts []contract.Contract,
) error {
	const op = "contract.Repository.InsertContractPaymentsTx"

	insertBuilder := squirrel.Insert("contract_payments").Columns(
		"contract_id",
		"pay_date",
		"pay_sum",
	)
	hasValues := false
	for _, contractEl := range contracts {
		for _, payment := range contractEl.ContractPayments {
			if payment.PayDate == "" || payment.PaySum == 0 {
				continue
			}
			insertBuilder = insertBuilder.Values(contractEl.ID, payment.PayDate, payment.PaySum)
			hasValues = true
		}
	}
	if !hasValues {
		return nil
	}

	insertBuilder = insertBuilder.Suffix(`
		ON CONFLICT (contract_id, pay_date)
		DO UPDATE SET pay_sum = EXCLUDED.pay_sum
		WHERE contract_payments.pay_sum IS DISTINCT FROM EXCLUDED.pay_sum
	`)
	query, args, err := insertBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if _, err = tx.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
