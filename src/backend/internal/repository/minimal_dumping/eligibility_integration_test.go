package minimaldumping

import (
	"context"
	"os"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestDiscountDetectorsUseCurrentPlansAndCompetitiveMethods(t *testing.T) {
	dsn := os.Getenv("PAYMENT_DETECTORS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("PAYMENT_DETECTORS_TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(t.Context(), dsn)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	tx, err := pool.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	_, err = tx.Exec(t.Context(), `
		INSERT INTO contracts (id,root_id,parent_id,deleted,crdate,fin_year,contract_sum,fakt_trade_name)
		SELECT id,CASE WHEN id=607 THEN 601 ELSE id END,CASE WHEN id=607 THEN 601 ELSE 0 END,
		       CASE WHEN id=606 THEN 1 ELSE 0 END,'2026-01-01',2026,
		       CASE WHEN id IN (601,602) THEN 99 WHEN id IN (603,605) THEN 100 ELSE 80 END,
		       CASE WHEN id=602 THEN 'Из одного источника путем прямого заключения договора'
		            ELSE 'Открытый конкурс' END
		FROM generate_series(601,607) id;
		INSERT INTO contract_plans (id,contract_id,amount,is_active,is_deleted)
		SELECT id,id,100,1,0 FROM generate_series(601,607) id;
		INSERT INTO contract_plans (id,contract_id,amount,is_active,is_deleted)
		VALUES (608,603,1,0,0),(609,604,900,0,0),(610,605,900,1,1);
	`)
	require.NoError(t, err)
	queries := db.New(tx)
	args := db.ProcessMinimalDumpingContractsParams{
		PercentageThreshold: 5, SumThreshold: 1,
		CompetitiveTradeMethods: indicator.CompetitiveTradeMethods(),
	}
	_, err = queries.ProcessMinimalDumpingContracts(t.Context(), args)
	require.NoError(t, err)
	var minimalIDs []int64
	require.NoError(t, tx.QueryRow(t.Context(), `
		SELECT array_agg(id ORDER BY id) FROM indicators.minimal_dumping WHERE NOT hidden
	`).Scan(&minimalIDs))
	require.Equal(t, []int64{601}, minimalIDs)

	_, err = queries.ProcessDumpingContracts(t.Context(), db.ProcessDumpingContractsParams{
		PercentageThreshold: 20, SumThreshold: 1,
	})
	require.NoError(t, err)
	var largeIDs []int64
	require.NoError(t, tx.QueryRow(t.Context(), `
		SELECT array_agg(id ORDER BY id) FROM indicators.super_dumping WHERE NOT hidden
	`).Scan(&largeIDs))
	require.Equal(t, []int64{604}, largeIDs)
	var planned float64
	require.NoError(t, tx.QueryRow(t.Context(), `
		SELECT total_planned_sum FROM indicators.super_dumping WHERE id=604
	`).Scan(&planned))
	require.Equal(t, float64(100), planned)

	for _, active := range []int{0, 1} {
		_, err = tx.Exec(t.Context(), `UPDATE contract_plans SET is_active=$1 WHERE id=601`, active)
		require.NoError(t, err)
		_, err = queries.ProcessMinimalDumpingContracts(t.Context(), args)
		require.NoError(t, err)
		var hidden bool
		require.NoError(t, tx.QueryRow(t.Context(), `
			SELECT hidden FROM indicators.minimal_dumping WHERE id=601
		`).Scan(&hidden))
		require.Equal(t, active == 0, hidden)
	}
}
