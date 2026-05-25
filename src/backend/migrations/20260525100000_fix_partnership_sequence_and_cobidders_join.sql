-- +goose Up
-- +goose NO TRANSACTION

ALTER TABLE partnerships.partnership_intensity_years
    ALTER COLUMN id TYPE BIGINT;

ALTER SEQUENCE partnerships.partnership_intensity_years_id_seq AS BIGINT;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_trd_buy_id_join
    ON contracts (trd_buy_id);

-- +goose Down
-- +goose NO TRANSACTION

DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_trd_buy_id_join;
