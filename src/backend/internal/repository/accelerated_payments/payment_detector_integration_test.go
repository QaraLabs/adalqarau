package acceleratedpayments

import (
	"context"
	"os"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestProcessProblematicContractsPaymentEligibilityPostgres(t *testing.T) {
	url := os.Getenv("PAYMENT_DETECTORS_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("PAYMENT_DETECTORS_TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(t.Context(), url)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	tx, err := pool.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })

	_, err = tx.Exec(t.Context(), `
INSERT INTO contracts (id, contract_number_sys, root_id, crdate, sign_date, contract_sum,
                       ref_contract_status_id, ref_contract_year_type_id, ref_contract_type_id,
                       ref_subject_type_id, deleted)
SELECT id, 'payment-test-' || id, id, '2026-01-01',
       CASE WHEN id = 306 THEN NULL ELSE '2026-01-10'::timestamptz END,
       100,390,1,1,2,CASE WHEN id = 307 THEN 1 ELSE 0 END
FROM generate_series(301,307) id;
INSERT INTO contract_payments (id, contract_id, pay_date, pay_sum) VALUES
    (301,301,'2026-01-11',10),
    (302,302,'2026-01-05',10),
    (303,303,'2026-01-11',-10),
    (304,304,'2026-01-11',0),
    (305,305,'2026-01-20',10),
    (306,306,'2026-01-02',10),
    (307,307,'2026-01-11',10);`)
	require.NoError(t, err)
	args := db.ProcessProblematicContractsParams{PaymentDays: 7, ContractStatusID: 390,
		ContractYearTypeID: 1, ContractTypeID: 1, SubjectTypeCustomer: 2,
		SubjectTypeSupplier: 3, SumThreshold: 1}
	q := db.New(tx)
	row, err := q.ProcessProblematicContracts(t.Context(), args)
	require.NoError(t, err)
	require.Equal(t, int64(2), row.UpsertedCount)
	var ids []int64
	rows, err := tx.Query(t.Context(), `SELECT id FROM indicators.accelerated_payments ORDER BY id`)
	require.NoError(t, err)
	for rows.Next() {
		var id int64
		require.NoError(t, rows.Scan(&id))
		ids = append(ids, id)
	}
	require.NoError(t, rows.Err())
	rows.Close()
	require.Equal(t, []int64{301, 306}, ids)

	_, err = tx.Exec(t.Context(), `UPDATE contract_payments SET pay_sum=-10 WHERE id=301`)
	require.NoError(t, err)
	row, err = q.ProcessProblematicContracts(t.Context(), args)
	require.NoError(t, err)
	require.Equal(t, int64(1), row.DeletedCount)
	var remaining int64
	require.NoError(t, tx.QueryRow(t.Context(), `SELECT id FROM indicators.accelerated_payments`).Scan(&remaining))
	require.Equal(t, int64(306), remaining)
}
