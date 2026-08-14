-- +goose Up
ALTER TABLE indicators.payment_without_act
    ADD COLUMN ref_enstru_code TEXT NOT NULL DEFAULT '',
    ADD COLUMN ref_enstru_name TEXT NOT NULL DEFAULT '',
    ADD COLUMN ref_units_code TEXT NOT NULL DEFAULT '';

WITH tru AS (
    SELECT p.id,
        COALESCE(MIN(TRIM(cp.ref_enstru_code)), '') AS code,
        COALESCE(MIN(COALESCE(NULLIF(cp.desc_ru, ''), NULLIF(cp.extra_desc_ru, ''), '')), '') AS name,
        COALESCE(MIN(cp.ref_units_code), '') AS unit
    FROM indicators.payment_without_act p
    INNER JOIN contract_plans cp ON cp.contract_id = p.contract_id
    WHERE COALESCE(cp.is_deleted, 0) = 0
        AND COALESCE(cp.is_active, 1) <> 0
        AND TRIM(COALESCE(cp.ref_enstru_code, '')) <> ''
    GROUP BY p.id
    HAVING COUNT(DISTINCT (
        TRIM(cp.ref_enstru_code), COALESCE(cp.ref_units_code, '')
    )) = 1
)
UPDATE indicators.payment_without_act p
SET ref_enstru_code = tru.code,
    ref_enstru_name = tru.name,
    ref_units_code = tru.unit
FROM tru
WHERE tru.id = p.id;

-- +goose Down
ALTER TABLE indicators.payment_without_act
    DROP COLUMN ref_units_code,
    DROP COLUMN ref_enstru_name,
    DROP COLUMN ref_enstru_code;
