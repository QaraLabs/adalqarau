-- +goose Up
-- +goose NO TRANSACTION
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_status_deviation_active
ON indicators.anomalous_prices (
    status,
    (GREATEST(COALESCE(enstru_deviation_pct, 0), COALESCE(goszakup_deviation_pct, 0))) DESC
)
WHERE hidden = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_contract_id_active
ON indicators.anomalous_prices (contract_id)
WHERE hidden = false;

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_anomalous_prices_contract_id_active;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_anomalous_prices_status_deviation_active;
