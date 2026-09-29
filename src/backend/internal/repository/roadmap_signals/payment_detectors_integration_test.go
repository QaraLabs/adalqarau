package roadmapsignals

import (
	"context"
	"os"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestPaymentRoadmapDetectorsPostgres(t *testing.T) {
	url := os.Getenv("PAYMENT_DETECTORS_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("PAYMENT_DETECTORS_TEST_DATABASE_URL is not set")
	}
	pool, poolErr := pgxpool.New(t.Context(), url)
	require.NoError(t, poolErr)
	t.Cleanup(pool.Close)

	t.Run("act anywhere in chain and net refund", func(t *testing.T) {
		tx, err := pool.Begin(t.Context())
		require.NoError(t, err)
		t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
		_, err = tx.Exec(t.Context(), `
INSERT INTO contracts (id, root_id, parent_id, contract_sum, fin_year, fakt_trade_name, crdate, sign_date)
VALUES (101,101,0,100,2026,'payment-test','2026-01-01','2026-01-10'),
       (102,101,101,100,2026,'payment-test','2026-01-01','2026-01-10'),
       (103,103,0,100,2026,'payment-test','2026-01-01','2026-01-10'),
       (104,104,0,100,2026,'payment-test','2026-01-01','2026-01-10'),
       (105,105,0,100,2026,'payment-test','2026-01-01','2026-01-10'),
       (106,106,0,100,2026,'payment-test','2026-01-01','2026-01-10');
INSERT INTO acts (contract_id, type_act, is_deleted) VALUES (102,'1',0),(104,'1',0),(103,'2',1);
INSERT INTO contract_payments (id, contract_id, pay_date, pay_sum) VALUES
       (101,101,'2026-01-11',90), (103,103,'2026-01-11',90),
       (105,105,'2026-01-11',90), (106,105,'2026-01-12',-90),
       (107,106,'2026-01-05',10);`)
		require.NoError(t, err)
		q := db.New(tx)
		args := db.ProcessPaymentWithoutActParams{MinCellContracts: 1, ActCoverageThreshold: 0.3,
			MinimumContractSum: 1, EarlyPaymentDays: 30, PaidShareThreshold: 0.8}
		row, err := q.ProcessPaymentWithoutAct(t.Context(), args)
		require.NoError(t, err)
		require.Equal(t, int64(1), row.ProcessedCount)
		var id int64
		var covered int32
		require.NoError(t, tx.QueryRow(t.Context(), `SELECT contract_id, coverage_act_contract_count
FROM indicators.payment_without_act WHERE hidden = false`).Scan(&id, &covered))
		require.Equal(t, int64(103), id)
		require.Equal(t, int32(2), covered)

		_, err = tx.Exec(t.Context(), `INSERT INTO acts (contract_id, type_act, is_deleted) VALUES (103,'1',0)`)
		require.NoError(t, err)
		row, err = q.ProcessPaymentWithoutAct(t.Context(), args)
		require.NoError(t, err)
		require.Zero(t, row.ProcessedCount)
		var hidden bool
		require.NoError(t, tx.QueryRow(t.Context(), `SELECT hidden FROM indicators.payment_without_act WHERE contract_id=103`).Scan(&hidden))
		require.True(t, hidden)
	})

	t.Run("zero MAD has no invented robust score", func(t *testing.T) {
		tx, err := pool.Begin(t.Context())
		require.NoError(t, err)
		t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
		_, err = tx.Exec(t.Context(), `
INSERT INTO contracts (id, root_id, parent_id, fin_year, fakt_trade_name, crdate)
SELECT id, id, 0, 2026, 'prepayment-test', '2026-01-01'
FROM generate_series(201,210) id;
INSERT INTO contract_plans (id, contract_id, ref_enstru_code, amount, prepayment)
SELECT id, id, CASE WHEN id <= 205 THEN 'A' ELSE 'B' END, 100,
       CASE id WHEN 205 THEN 51 WHEN 206 THEN 50 WHEN 207 THEN 51
               WHEN 208 THEN 52 WHEN 209 THEN 53 WHEN 210 THEN 100 ELSE 50 END
FROM generate_series(201,210) id;`)
		require.NoError(t, err)
		row, err := db.New(tx).ProcessAnomalousPrepayments(t.Context(), db.ProcessAnomalousPrepaymentsParams{
			MinGroupSize: 5, MinimumPrepayment: 50, MinimumRobustDeviation: 3, EarlyPaymentDays: 15,
		})
		require.NoError(t, err)
		require.Equal(t, int64(1), row.ProcessedCount)
		var contractID int64
		require.NoError(t, tx.QueryRow(t.Context(), `SELECT contract_id FROM indicators.anomalous_prepayment WHERE hidden = false`).Scan(&contractID))
		require.Equal(t, int64(210), contractID)
	})
}
