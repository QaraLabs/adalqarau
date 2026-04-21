package anomalous_prices

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const minReliableEnstruMedianRecords = 3
const anomalousPricesStatementTimeout = "0"

// Unit code mapping: OKEI numeric codes to text names used in enstru_price_data.
// ENS-TRU medians are only used when enough source records exist, while
// Goszakup medians are calculated from historical contract prices.
var processAnomalousPricesQuery = fmt.Sprintf(`
	WITH unit_mapping AS (
		SELECT '166' as code, 'Килограмм' as name UNION ALL
		SELECT '796', 'Штука' UNION ALL
		SELECT '168', 'Тонна' UNION ALL
		SELECT '112', 'Литр' UNION ALL
		SELECT '5114', 'Упаковка' UNION ALL
		SELECT '625', 'Лист' UNION ALL
		SELECT '778', 'Рулон' UNION ALL
		SELECT '736', 'Пара' UNION ALL
		SELECT '839', 'Комплект' UNION ALL
		SELECT '055', 'Метр квадратный' UNION ALL
		SELECT '006', 'Метр' UNION ALL
		SELECT '113', 'Кубический метр' UNION ALL
		SELECT '384', 'Тысяча штук' UNION ALL
		SELECT '163', 'Грамм' UNION ALL
		SELECT '111', 'Миллилитр' UNION ALL
		SELECT '704', 'Набор' UNION ALL
		SELECT '657', 'Изделие' UNION ALL
		SELECT '642', 'Единица'
	),
	enstru_medians AS (
		SELECT
			ref_enstru_code,
			ref_units_code,
			year,
			median_price
		FROM enstru_price_data
		WHERE median_price > 0
			AND jsonb_array_length(data) >= %d
			AND ($3::int IS NULL OR year = $3)
	),
	goszakup_medians AS (
		SELECT
			cp.ref_enstru_code,
			cp.ref_units_code,
			c.fin_year as year,
			PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY cp.price) as median_price
		FROM contract_plans cp
		INNER JOIN contracts c ON cp.contract_id = c.id
		WHERE cp.ref_enstru_code IS NOT NULL
			AND cp.ref_units_code IS NOT NULL
			AND cp.price > 0
			AND c.id = c.root_id
			AND ($3::int IS NULL OR c.fin_year = $3)
		GROUP BY cp.ref_enstru_code, cp.ref_units_code, c.fin_year
		HAVING COUNT(*) >= 3
	),
	contract_items AS (
		SELECT
			cp.id as plan_id,
			cp.contract_id,
			cp.ref_enstru_code,
			CASE
				WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
				THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
				WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL
				THEN TRIM(cp.desc_ru)
				WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
				THEN TRIM(cp.extra_desc_ru)
				ELSE ''
			END as ref_enstru_name,
			cp.ref_units_code,
			um.name as units_name,
			cp.price as actual_price,
			c.customer_bin,
			c.supplier_bin,
			c.region_id,
			c.fin_year as year,
			COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) as month
		FROM contract_plans cp
		INNER JOIN contracts c ON cp.contract_id = c.id
		INNER JOIN unit_mapping um ON um.code = cp.ref_units_code
		WHERE cp.ref_enstru_code IS NOT NULL
			AND cp.ref_units_code IS NOT NULL
			AND cp.price >= $2
			AND c.id = c.root_id
			AND ($3::int IS NULL OR c.fin_year = $3)
	),
	price_comparison AS (
		SELECT
			ci.plan_id,
			ci.contract_id,
			ci.ref_enstru_code,
			ci.ref_enstru_name,
			ci.ref_units_code,
			ci.actual_price,
			ci.customer_bin,
			ci.supplier_bin,
			ci.region_id,
			ci.year,
			ci.month,
			em.median_price as enstru_median,
			CASE WHEN em.median_price > 0
				THEN ABS((ci.actual_price - em.median_price) * 100.0 / em.median_price)
				ELSE NULL
			END as enstru_deviation_pct,
			gm.median_price as goszakup_median,
			CASE WHEN gm.median_price > 0
				THEN ABS((ci.actual_price - gm.median_price) * 100.0 / gm.median_price)
				ELSE NULL
			END as goszakup_deviation_pct
		FROM contract_items ci
		LEFT JOIN enstru_medians em
			ON ci.ref_enstru_code = em.ref_enstru_code
			AND ci.units_name = em.ref_units_code
			AND ci.year = em.year
		LEFT JOIN goszakup_medians gm
			ON ci.ref_enstru_code = gm.ref_enstru_code
			AND ci.ref_units_code = gm.ref_units_code
			AND ci.year = gm.year
		WHERE (
				em.median_price > 0
				AND ABS((ci.actual_price - em.median_price) * 100.0 / em.median_price) >= $1
			)
			OR (
				gm.median_price > 0
				AND ABS((ci.actual_price - gm.median_price) * 100.0 / gm.median_price) >= $1
			)
	),
	hidden AS (
		UPDATE indicators.anomalous_prices ap
		SET hidden = true
		WHERE hidden = false
			AND NOT EXISTS (
				SELECT 1 FROM price_comparison pc
				WHERE pc.contract_id = ap.contract_id
					AND pc.plan_id = ap.contract_plan_id
			)
		RETURNING ap.id
	),
	unhidden AS (
		UPDATE indicators.anomalous_prices ap
		SET hidden = false
		WHERE hidden = true
			AND EXISTS (
				SELECT 1 FROM price_comparison pc
				WHERE pc.contract_id = ap.contract_id
					AND pc.plan_id = ap.contract_plan_id
			)
		RETURNING ap.id
	),
	inserted AS (
		INSERT INTO indicators.anomalous_prices (
			contract_id, contract_plan_id, ref_enstru_code, ref_enstru_name, ref_units_code,
			actual_price, enstru_median_price, enstru_deviation_pct,
			goszakup_median_price, goszakup_deviation_pct,
			customer_bin, supplier_bin, region_id, year, month, hidden
		)
		SELECT
			contract_id, plan_id, ref_enstru_code, ref_enstru_name, ref_units_code,
			actual_price, enstru_median, enstru_deviation_pct,
			goszakup_median, goszakup_deviation_pct,
			customer_bin, supplier_bin, region_id, year, month, false
		FROM price_comparison
		ON CONFLICT (contract_id, contract_plan_id) DO UPDATE SET
			actual_price = EXCLUDED.actual_price,
			ref_enstru_name = EXCLUDED.ref_enstru_name,
			enstru_median_price = EXCLUDED.enstru_median_price,
			enstru_deviation_pct = EXCLUDED.enstru_deviation_pct,
			goszakup_median_price = EXCLUDED.goszakup_median_price,
			goszakup_deviation_pct = EXCLUDED.goszakup_deviation_pct,
			customer_bin = EXCLUDED.customer_bin,
			supplier_bin = EXCLUDED.supplier_bin,
			region_id = EXCLUDED.region_id,
			year = EXCLUDED.year,
			month = EXCLUDED.month,
			hidden = false
		RETURNING id
	)
	SELECT
		(SELECT COUNT(*) FROM hidden),
		(SELECT COUNT(*) FROM inserted)
`, minReliableEnstruMedianRecords)

type Repository struct {
	pool database.DBPool
}

func NewRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) ProcessAnomalousPrices(
	ctx context.Context,
	threshold float64,
	minPrice float64,
	year *int,
) error {
	start := time.Now()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin anomalous prices transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	_, err = tx.Exec(ctx, "SET LOCAL statement_timeout = '"+anomalousPricesStatementTimeout+"'")
	if err != nil {
		return fmt.Errorf("set anomalous prices statement timeout: %w", err)
	}

	var hiddenCount, upsertedCount int
	err = tx.QueryRow(ctx, processAnomalousPricesQuery, threshold, minPrice, year).
		Scan(&hiddenCount, &upsertedCount)
	if err != nil {
		return fmt.Errorf("failed to process anomalous prices: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit anomalous prices transaction: %w", err)
	}

	logger.Info(ctx, "Processed anomalous prices",
		"hidden", hiddenCount,
		"upserted", upsertedCount,
		"threshold", threshold,
		"min_price", minPrice,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}

func (r *Repository) ListAnomalousPricesYears(ctx context.Context) ([]int, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT fin_year
		FROM contracts
		WHERE fin_year IS NOT NULL
		ORDER BY fin_year DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list anomalous years: %w", err)
	}
	defer rows.Close()

	var years []int
	for rows.Next() {
		var year int
		if scanErr := rows.Scan(&year); scanErr != nil {
			return nil, fmt.Errorf("scan anomalous year: %w", scanErr)
		}
		years = append(years, year)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate anomalous years: %w", err)
	}

	return years, nil
}
