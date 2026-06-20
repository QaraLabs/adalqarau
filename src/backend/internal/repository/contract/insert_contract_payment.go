package contract

import (
	"context"
	"fmt"
	"strings"
	"time"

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

	payDate := strings.TrimSpace(payment.PayDate)
	if payDate == "" {
		return nil
	}

	err := r.queries.UpsertContractPayment(ctx, db.UpsertContractPaymentParams{
		ContractID: contractID,
		PayDate:    payDate,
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

	payDate := strings.TrimSpace(payment.PayDate)
	if payDate == "" {
		return nil
	}

	err := r.queries.WithTx(tx).UpsertContractPayment(ctx, db.UpsertContractPaymentParams{
		ContractID: contractID,
		PayDate:    payDate,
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

	payments := collectUniqueContractPayments(contracts)
	if len(payments) == 0 {
		return nil
	}

	insertBuilder := squirrel.Insert("contract_payments").Columns(
		"contract_id",
		"pay_date",
		"pay_sum",
	)
	for _, payment := range payments {
		insertBuilder = insertBuilder.Values(payment.contractID, payment.payDate, payment.paySum)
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

type contractPaymentRow struct {
	contractID int64
	payDate    string
	paySum     float64
}

type contractPaymentKey struct {
	contractID int64
	payDate    string
}

func collectUniqueContractPayments(contracts []contract.Contract) []contractPaymentRow {
	payments := make([]contractPaymentRow, 0)
	indexByKey := make(map[contractPaymentKey]int)

	for _, contractEl := range contracts {
		for _, payment := range contractEl.ContractPayments {
			payDate := strings.TrimSpace(payment.PayDate)
			if payDate == "" || payment.PaySum == 0 {
				continue
			}

			key := contractPaymentKey{
				contractID: contractEl.ID,
				payDate:    normalizedPaymentDateKey(payDate),
			}
			row := contractPaymentRow{
				contractID: contractEl.ID,
				payDate:    payDate,
				paySum:     payment.PaySum,
			}

			if index, ok := indexByKey[key]; ok {
				payments[index] = row
				continue
			}

			indexByKey[key] = len(payments)
			payments = append(payments, row)
		}
	}

	if len(payments) == 0 {
		return nil
	}

	return payments
}

func normalizedPaymentDateKey(payDate string) string {
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	} {
		parsedAt, err := time.Parse(layout, payDate)
		if err == nil {
			return parsedAt.Format("2006-01-02 15:04:05")
		}
	}

	return payDate
}
