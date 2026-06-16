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
LIMIT $1 OFFSET $2;

-- name: ListExistingEnstruYears :many
SELECT year
FROM enstru_price_data
WHERE ref_enstru_code = $1
    AND ref_units_code = $2
ORDER BY year ASC;

-- name: ListDistinctUnitsForEnstru :many
SELECT DISTINCT ref_units_code
FROM contract_plans
WHERE ref_enstru_code = $1
    AND ref_units_code IS NOT NULL
    AND LENGTH(ref_units_code) > 0
ORDER BY ref_units_code;

-- name: HasPriceData :one
SELECT EXISTS (
    SELECT 1
    FROM enstru_price_data
    WHERE ref_enstru_code = $1
        AND ref_units_code = $2
        AND year = $3
);

-- name: ListContractPlansBatch :many
SELECT id, ref_enstru_code, ref_units_code
FROM contract_plans
WHERE id > $1
    AND ref_enstru_code IS NOT NULL
    AND ref_units_code IS NOT NULL
    AND LENGTH(ref_enstru_code) > 0
    AND LENGTH(ref_units_code) > 0
ORDER BY id ASC
LIMIT $2;

-- name: UpsertPriceData :one
INSERT INTO enstru_price_data (
    ref_enstru_code, ref_units_code, year, data, median_price, created_at, updated_at
) VALUES (
    $1,
    $2,
    $3,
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
