-- +goose Up
SET LOCAL statement_timeout = '45min';

-- Cached aggregates have no algorithm version of their own. Remove v1 values
-- before any reader can mistake them for v2 scores.
TRUNCATE analytics_company_risk_yearly, analytics_company_risk_monthly;
DROP MATERIALIZED VIEW IF EXISTS mv_company_risk_trend;
DROP MATERIALIZED VIEW IF EXISTS mv_company_risk;
DROP MATERIALIZED VIEW IF EXISTS analytics_company_regional_risk_history;
DROP MATERIALIZED VIEW IF EXISTS analytics_company_regional_risk;

CREATE MATERIALIZED VIEW mv_company_risk AS
SELECT role.bin AS company_bin,
    LEAST(100, GREATEST(0, ROUND(AVG(s.score) * 0.6 + MAX(s.score) * 0.4)))::int AS risk_score,
    COUNT(*)::int AS suspicious_contracts_count,
    COUNT(*) FILTER (WHERE s.risk_level = 'high')::int AS high_risk_contracts_count,
    COUNT(*) FILTER (WHERE s.risk_level = 'medium')::int AS medium_risk_contracts_count,
    COUNT(*) FILTER (WHERE s.risk_level = 'low')::int AS low_risk_contracts_count
FROM suspicious_contract_scores s
JOIN contracts c ON c.id = s.contract_id
CROSS JOIN LATERAL (
    SELECT DISTINCT bin FROM unnest(ARRAY[c.customer_bin, c.supplier_bin]) r(bin)
    WHERE bin <> ''
) role
WHERE s.algorithm_version = 2 AND s.risk_level <> 'unknown'
GROUP BY role.bin
WITH NO DATA;
CREATE UNIQUE INDEX idx_mv_company_risk_bin ON mv_company_risk (company_bin);
CREATE INDEX idx_mv_company_risk_score ON mv_company_risk (risk_score DESC, company_bin) WHERE risk_score > 0;
REFRESH MATERIALIZED VIEW mv_company_risk;

-- One contract contributes at most once per month, using its latest v2 score.
CREATE MATERIALIZED VIEW mv_company_risk_trend AS
WITH latest_scores AS (
    SELECT DISTINCT ON (contract_id, DATE_TRUNC('month', calculated_at)) *
    FROM suspicious_contract_score_history
    WHERE algorithm_version = 2 AND risk_level <> 'unknown'
      AND calculated_at >= DATE_TRUNC('month', NOW()) - INTERVAL '5 months'
    ORDER BY contract_id, DATE_TRUNC('month', calculated_at), calculated_at DESC, id DESC
)
SELECT role.bin AS company_bin,
    TO_CHAR(DATE_TRUNC('month', s.calculated_at), 'YYYY-MM') AS period,
    LEAST(100, GREATEST(0, ROUND(AVG(s.score) * 0.6 + MAX(s.score) * 0.4)))::int AS risk_score,
    COUNT(*)::int AS contracts_count
FROM latest_scores s
JOIN contracts c ON c.id = s.contract_id
CROSS JOIN LATERAL (
    SELECT DISTINCT bin FROM unnest(ARRAY[c.customer_bin, c.supplier_bin]) r(bin)
    WHERE bin <> ''
) role
GROUP BY role.bin, DATE_TRUNC('month', s.calculated_at)
WITH NO DATA;
CREATE UNIQUE INDEX idx_mv_company_risk_trend_company_period ON mv_company_risk_trend (company_bin, period);
REFRESH MATERIALIZED VIEW mv_company_risk_trend;

CREATE MATERIALIZED VIEW analytics_company_regional_risk AS
SELECT role.bin, c.fin_year AS year, c.region_id,
    SUM(s.score)::bigint AS score_sum, COUNT(*)::bigint AS score_count, MAX(s.score)::int AS score_max,
    COUNT(*)::int AS contracts_count,
    COUNT(*) FILTER (WHERE s.risk_level = 'high')::int AS high_count,
    COUNT(*) FILTER (WHERE s.risk_level = 'medium')::int AS medium_count,
    COUNT(*) FILTER (WHERE s.risk_level = 'low')::int AS low_count
FROM suspicious_contract_scores s
JOIN contracts c ON c.id = s.contract_id
CROSS JOIN LATERAL (
    SELECT DISTINCT bin FROM unnest(ARRAY[c.customer_bin, c.supplier_bin]) r(bin)
    WHERE bin <> ''
) role
WHERE s.algorithm_version = 2 AND s.risk_level <> 'unknown'
GROUP BY role.bin, c.fin_year, c.region_id
WITH NO DATA;
CREATE UNIQUE INDEX analytics_company_regional_risk_key ON analytics_company_regional_risk (bin, year, region_id);
CREATE INDEX analytics_company_regional_risk_scope ON analytics_company_regional_risk (region_id, bin);
REFRESH MATERIALIZED VIEW analytics_company_regional_risk;

CREATE MATERIALIZED VIEW analytics_company_regional_risk_history AS
WITH latest_scores AS (
    SELECT DISTINCT ON (contract_id, DATE_TRUNC('month', calculated_at)) *
    FROM suspicious_contract_score_history
    WHERE algorithm_version = 2 AND risk_level <> 'unknown'
    ORDER BY contract_id, DATE_TRUNC('month', calculated_at), calculated_at DESC, id DESC
)
SELECT role.bin, c.fin_year AS year, c.region_id,
    DATE_TRUNC('month', s.calculated_at)::date AS period,
    SUM(s.score)::bigint AS score_sum, COUNT(*)::bigint AS score_count, MAX(s.score)::int AS score_max,
    COUNT(*)::int AS contracts_count,
    COUNT(*) FILTER (WHERE s.risk_level = 'high')::int AS high_count,
    COUNT(*) FILTER (WHERE s.risk_level = 'medium')::int AS medium_count,
    COUNT(*) FILTER (WHERE s.risk_level = 'low')::int AS low_count
FROM latest_scores s
JOIN contracts c ON c.id = s.contract_id
CROSS JOIN LATERAL (
    SELECT DISTINCT bin FROM unnest(ARRAY[c.customer_bin, c.supplier_bin]) r(bin)
    WHERE bin <> ''
) role
GROUP BY role.bin, c.fin_year, c.region_id, DATE_TRUNC('month', s.calculated_at)
WITH NO DATA;
CREATE UNIQUE INDEX analytics_company_regional_risk_history_key ON analytics_company_regional_risk_history (bin, year, region_id, period);
CREATE INDEX analytics_company_regional_risk_history_scope ON analytics_company_regional_risk_history (region_id, bin);
REFRESH MATERIALIZED VIEW analytics_company_regional_risk_history;

-- +goose Down
-- Historical v1 projection values cannot be reconstructed from versioned caches.
SELECT 1;
