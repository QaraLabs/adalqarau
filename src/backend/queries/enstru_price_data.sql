-- name: ListDistinctEnstruCodes :many
SELECT DISTINCT
    ref_enstru_code,
    ref_units_code
FROM contract_plans
WHERE ref_enstru_code IS NOT NULL
    AND ref_units_code IS NOT NULL
    AND LENGTH(ref_enstru_code) > 0
    AND LENGTH(ref_units_code) > 0
ORDER BY ref_enstru_code, ref_units_code
LIMIT sqlc.arg('limit_count') OFFSET sqlc.arg('offset_count');

-- name: ListExistingEnstruYears :many
SELECT year
FROM enstru_price_data
WHERE ref_enstru_code = sqlc.arg('ref_enstru_code')
    AND ref_units_code = sqlc.arg('ref_units_code')
ORDER BY year ASC;

-- name: ListDistinctUnitsForEnstru :many
SELECT DISTINCT ref_units_code
FROM contract_plans
WHERE ref_enstru_code = sqlc.arg('ref_enstru_code')
    AND ref_units_code IS NOT NULL
    AND LENGTH(ref_units_code) > 0
ORDER BY ref_units_code;

-- name: HasPriceData :one
SELECT EXISTS (
    SELECT 1
    FROM enstru_price_data
    WHERE ref_enstru_code = sqlc.arg('ref_enstru_code')
        AND ref_units_code = sqlc.arg('ref_units_code')
        AND year = sqlc.arg('year')
);

-- name: ListContractPlansBatch :many
SELECT id, ref_enstru_code, ref_units_code
FROM contract_plans
WHERE id > sqlc.arg('last_id')
    AND ref_enstru_code IS NOT NULL
    AND ref_units_code IS NOT NULL
    AND LENGTH(ref_enstru_code) > 0
    AND LENGTH(ref_units_code) > 0
ORDER BY id ASC
LIMIT sqlc.arg('limit_count');

-- name: UpsertPriceData :one
INSERT INTO enstru_price_data (
    ref_enstru_code, ref_units_code, year, data, median_price, created_at, updated_at
) VALUES (
    sqlc.arg('ref_enstru_code'),
    sqlc.arg('ref_units_code'),
    sqlc.arg('year'),
    convert_from(sqlc.arg('data')::bytea, 'UTF8')::jsonb,
    sqlc.narg('median_price')::numeric,
    NOW(),
    NOW()
)
ON CONFLICT (ref_enstru_code, ref_units_code, year)
DO UPDATE SET
    data = EXCLUDED.data,
    median_price = EXCLUDED.median_price,
    updated_at = NOW()
RETURNING id;
