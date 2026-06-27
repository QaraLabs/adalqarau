-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_plans_enstru_unit_price
    ON contract_plans (ref_enstru_code, ref_units_code, price)
    WHERE ref_enstru_code IS NOT NULL
        AND ref_units_code IS NOT NULL
        AND price > 0;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_plans_enstru_unit_price;
