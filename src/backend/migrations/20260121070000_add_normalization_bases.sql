-- +goose Up
-- +goose StatementBegin

-- Add normalization base columns to analytics_market_stats (by year)
ALTER TABLE analytics_market_stats
ADD COLUMN IF NOT EXISTS contracts_10m_count BIGINT NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS direct_contracts_count BIGINT NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS items_100k_count BIGINT NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS unique_pairs_count BIGINT NOT NULL DEFAULT 0;

COMMENT ON COLUMN analytics_market_stats.contracts_10m_count IS 'Contracts with sum >= 10M tenge (base for main indicators)';
COMMENT ON COLUMN analytics_market_stats.direct_contracts_count IS 'Direct procurement contracts (base for CONTRACT_FRAGMENTATION)';
COMMENT ON COLUMN analytics_market_stats.items_100k_count IS 'Contract items with price >= 100K tenge (base for ANOMALOUS_PRICES)';
COMMENT ON COLUMN analytics_market_stats.unique_pairs_count IS 'Unique customer-supplier pairs (base for PARTNERSHIP_INTENSITY)';

-- Add normalization base columns to analytics_indicators_by_region (by region)
ALTER TABLE analytics_indicators_by_region
ADD COLUMN IF NOT EXISTS contracts_10m_count BIGINT NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS direct_contracts_count BIGINT NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS items_100k_count BIGINT NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS unique_pairs_count BIGINT NOT NULL DEFAULT 0;

COMMENT ON COLUMN analytics_indicators_by_region.contracts_10m_count IS 'Contracts with sum >= 10M tenge in region';
COMMENT ON COLUMN analytics_indicators_by_region.direct_contracts_count IS 'Direct procurement contracts in region';
COMMENT ON COLUMN analytics_indicators_by_region.items_100k_count IS 'Contract items with price >= 100K tenge in region';
COMMENT ON COLUMN analytics_indicators_by_region.unique_pairs_count IS 'Unique customer-supplier pairs in region';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE analytics_market_stats
DROP COLUMN IF EXISTS contracts_10m_count,
DROP COLUMN IF EXISTS direct_contracts_count,
DROP COLUMN IF EXISTS items_100k_count,
DROP COLUMN IF EXISTS unique_pairs_count;

ALTER TABLE analytics_indicators_by_region
DROP COLUMN IF EXISTS contracts_10m_count,
DROP COLUMN IF EXISTS direct_contracts_count,
DROP COLUMN IF EXISTS items_100k_count,
DROP COLUMN IF EXISTS unique_pairs_count;

-- +goose StatementEnd
