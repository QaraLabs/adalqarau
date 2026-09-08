package companyindicators

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func testUnitQuantityLookupPlans(t *testing.T, pool *pgxpool.Pool) {
	ctx := t.Context()
	_, err := pool.Exec(ctx, `INSERT INTO indicators.unit_quantity_anomalies
  (id,evidence_key,contract_id,contract_plan_id,year,calculated_at)
  SELECT 2000000+i,'lookup-plan-'||i,3000000+i,4000000+i,2024,
   '2024-01-01'::timestamptz+i*interval '1 second'
  FROM generate_series(1,20000) i;
  ANALYZE indicators.unit_quantity_anomalies;`)
	require.NoError(t, err)
	for _, test := range []struct{ name, query, index string }{
		{"id or contract", `SELECT id FROM indicators.unit_quantity_anomalies
   WHERE hidden=false AND year=2024 AND (id=3010000 OR contract_id=3010000)`,
			"idx_unit_quantity_anomalies_contract_id"},
		{"latest calculation", `SELECT MAX(calculated_at) FROM indicators.unit_quantity_anomalies
   WHERE hidden=false`, "idx_unit_quantity_anomalies_calculated_at"},
	} {
		t.Run(test.name, func(t *testing.T) {
			rows, queryErr := pool.Query(ctx, "EXPLAIN "+test.query)
			require.NoError(t, queryErr)
			plan, queryErr := pgx.CollectRows(rows, pgx.RowTo[string])
			require.NoError(t, queryErr)
			require.Contains(t, strings.Join(plan, "\n"), test.index)
		})
	}
}

func testJointAndDuplicateLookupPlans(t *testing.T, pool *pgxpool.Pool) {
	ctx := t.Context()
	_, err := pool.Exec(ctx, `INSERT INTO indicators.duplicate_plan_costs
  (id,evidence_key,customer_bin,supplier_bin,year)
  SELECT 5000000+i,'bin-plan-'||i,(500000000000+i)::text,(600000000000+i)::text,2024
  FROM generate_series(1,20000) i;
  ANALYZE indicators.duplicate_plan_costs;
  UPDATE partnerships.joint_bidders_recalculation_request
  SET active_serving_generation=1, active_serving_through_year=2024 WHERE singleton;`)
	require.NoError(t, err)
	for _, arity := range []int{2, 3} {
		thirdColumn, thirdValue := "", ""
		if arity == 3 {
			thirdColumn = ",participant_bin_3"
			thirdValue = ",(700000000000+i)::text"
		}
		_, err = pool.Exec(ctx, fmt.Sprintf(`INSERT INTO partnerships.joint_bidders_%d_identity
   (id,participant_bin_1,participant_bin_2%s,year,month)
   SELECT 5000000+i,(500000000000+i)::text,(600000000000+i)::text%s,2024,6
   FROM generate_series(1,20000) i;
   INSERT INTO partnerships.joint_bidders_%d_years
   (id,participant_bin_1,participant_bin_2%s,year,month,generation)
   SELECT 5000000+i,(500000000000+i)::text,(600000000000+i)::text%s,2024,6,g
   FROM generate_series(1,20000) i CROSS JOIN generate_series(0,1) g;
   ANALYZE partnerships.joint_bidders_%d_identity;
   ANALYZE partnerships.joint_bidders_%d_years;`, arity, thirdColumn, thirdValue, arity, thirdColumn, thirdValue, arity, arity))
		require.NoError(t, err)
	}
	for _, test := range []struct {
		name, query string
		indexes     []string
	}{
		{"duplicate BIN", `SELECT id FROM indicators.duplicate_plan_costs WHERE hidden=false
   AND (customer_bin='600000010000' OR supplier_bin='600000010000') ORDER BY year DESC,id LIMIT 20`,
			[]string{"idx_duplicate_plan_costs_customer_bin", "idx_duplicate_plan_costs_supplier_bin"}},
		{"joint pair BIN", `SELECT id FROM partnerships.joint_bidders_2_active WHERE hidden=false AND year>0
   AND (participant_bin_1='600000010000' OR participant_bin_2='600000010000') ORDER BY year DESC,id LIMIT 20`,
			[]string{"idx_joint_bidders_2_participant_2_bin"}},
		{"joint triple BIN", `SELECT id FROM partnerships.joint_bidders_3_active WHERE hidden=false AND year>0
   AND (participant_bin_1='700000010000' OR participant_bin_2='700000010000' OR participant_bin_3='700000010000') ORDER BY year DESC,id LIMIT 20`,
			[]string{"idx_joint_bidders_3_participant_2_bin", "idx_joint_bidders_3_participant_3_bin"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			rows, queryErr := pool.Query(ctx, "EXPLAIN "+test.query)
			require.NoError(t, queryErr)
			plan, queryErr := pgx.CollectRows(rows, pgx.RowTo[string])
			require.NoError(t, queryErr)
			for _, index := range test.indexes {
				require.Contains(t, strings.Join(plan, "\n"), index)
			}
			rows, queryErr = pool.Query(ctx, test.query)
			require.NoError(t, queryErr)
			ids, queryErr := pgx.CollectRows(rows, pgx.RowTo[int64])
			require.NoError(t, queryErr)
			// The serving view must exclude the previous generation of the same signal.
			require.Equal(t, []int64{5010000}, ids)
		})
	}
}
