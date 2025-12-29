package anomalous_prices

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

type Repository struct {
	pool database.DBPool
}

func NewRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) ProcessAnomalousPrices(ctx context.Context, threshold float64) error {
	start := time.Now()

	// Unit code mapping: OKEI numeric codes to text names used in enstru_price_data
	const query = `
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
		contract_items AS (
			SELECT
				cp.id as plan_id,
				cp.contract_id,
				cp.ref_enstru_code,
				cp.ref_units_code,
				um.name as units_name,
				cp.price as actual_price,
				c.customer_bin,
				c.supplier_bin,
				c.region_id,
				c.fin_year as year
			FROM contract_plans cp
			INNER JOIN contracts c ON cp.contract_id = c.id
			INNER JOIN unit_mapping um ON um.code = cp.ref_units_code
			WHERE cp.ref_enstru_code IS NOT NULL
				AND cp.ref_units_code IS NOT NULL
				AND cp.price > 0
				AND c.id = c.root_id
		),
		price_comparison AS (
			SELECT
				ci.plan_id,
				ci.contract_id,
				ci.ref_enstru_code,
				ci.ref_units_code,
				ci.actual_price,
				ci.customer_bin,
				ci.supplier_bin,
				ci.region_id,
				ci.year,
				epd.median_price,
				ABS((ci.actual_price - epd.median_price) * 100.0 / epd.median_price) as deviation_pct
			FROM contract_items ci
			INNER JOIN enstru_price_data epd
				ON ci.ref_enstru_code = epd.ref_enstru_code
				AND ci.units_name = epd.ref_units_code
				AND ci.year = epd.year
			WHERE epd.median_price > 0
				AND ABS((ci.actual_price - epd.median_price) * 100.0 / epd.median_price) >= $1
		),
		deleted AS (
			DELETE FROM anomalous_prices ap
			WHERE NOT EXISTS (
				SELECT 1 FROM price_comparison pc
				WHERE pc.contract_id = ap.contract_id
					AND pc.plan_id = ap.contract_plan_id
			)
			RETURNING ap.id
		),
		inserted AS (
			INSERT INTO anomalous_prices (
				contract_id, contract_plan_id, ref_enstru_code, ref_units_code,
				actual_price, median_price, deviation_percentage,
				customer_bin, supplier_bin, region_id, year
			)
			SELECT
				contract_id, plan_id, ref_enstru_code, ref_units_code,
				actual_price, median_price, deviation_pct,
				customer_bin, supplier_bin, region_id, year
			FROM price_comparison
			ON CONFLICT (contract_id, contract_plan_id) DO UPDATE SET
				actual_price = EXCLUDED.actual_price,
				median_price = EXCLUDED.median_price,
				deviation_percentage = EXCLUDED.deviation_percentage,
				customer_bin = EXCLUDED.customer_bin,
				supplier_bin = EXCLUDED.supplier_bin,
				region_id = EXCLUDED.region_id,
				year = EXCLUDED.year
			RETURNING id
		)
		SELECT
			(SELECT COUNT(*) FROM deleted),
			(SELECT COUNT(*) FROM inserted)
	`

	var deletedCount, upsertedCount int
	err := r.pool.QueryRow(ctx, query, threshold).Scan(&deletedCount, &upsertedCount)
	if err != nil {
		return fmt.Errorf("failed to process anomalous prices: %w", err)
	}

	logger.Info(ctx, "Processed anomalous prices",
		"deleted", deletedCount,
		"upserted", upsertedCount,
		"threshold", threshold,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
