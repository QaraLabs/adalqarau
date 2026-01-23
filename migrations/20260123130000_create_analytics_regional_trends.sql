-- +goose Up
-- Create cache table for regional trends data
CREATE TABLE IF NOT EXISTS analytics_regional_trends (
    region_id INT NOT NULL,
    fin_year INT NOT NULL,
    contracts_count BIGINT NOT NULL DEFAULT 0,
    contracts_10m_count BIGINT NOT NULL DEFAULT 0,
    direct_contracts_count BIGINT NOT NULL DEFAULT 0,
    items_100k_count BIGINT NOT NULL DEFAULT 0,
    unique_pairs_count BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    PRIMARY KEY (region_id, fin_year)
);

-- Create index for fast lookups
CREATE INDEX IF NOT EXISTS idx_analytics_regional_trends_region
    ON analytics_regional_trends (region_id);

-- Populate cache with current data
INSERT INTO analytics_regional_trends (region_id, fin_year, contracts_count, contracts_10m_count, direct_contracts_count, unique_pairs_count)
SELECT
    region_id,
    fin_year,
    COUNT(*) as contracts_count,
    COUNT(*) FILTER (WHERE contract_sum >= 10000000 OR fakt_sum >= 10000000) as contracts_10m_count,
    COUNT(*) FILTER (WHERE fakt_trade_name ILIKE '%прямо%' OR fakt_trade_name ILIKE '%одного источника%') as direct_contracts_count,
    COUNT(DISTINCT (customer_bin, supplier_bin)) FILTER (WHERE customer_bin IS NOT NULL AND supplier_bin IS NOT NULL) as unique_pairs_count
FROM contracts
WHERE fin_year > 0 AND region_id > 0
GROUP BY region_id, fin_year
ON CONFLICT (region_id, fin_year) DO UPDATE SET
    contracts_count = EXCLUDED.contracts_count,
    contracts_10m_count = EXCLUDED.contracts_10m_count,
    direct_contracts_count = EXCLUDED.direct_contracts_count,
    unique_pairs_count = EXCLUDED.unique_pairs_count,
    updated_at = NOW();

-- +goose Down
DROP TABLE IF EXISTS analytics_regional_trends;
