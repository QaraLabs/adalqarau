-- +goose Up
-- +goose NO TRANSACTION

DROP MATERIALIZED VIEW IF EXISTS mv_company_risk;

CREATE MATERIALIZED VIEW mv_company_risk AS
WITH risk_source AS (
    SELECT c.customer_bin AS company_bin, scs.contract_id, scs.score
    FROM suspicious_contract_scores scs
    INNER JOIN contracts c ON c.id = scs.contract_id
    WHERE c.customer_bin <> ''

    UNION

    SELECT c.supplier_bin AS company_bin, scs.contract_id, scs.score
    FROM suspicious_contract_scores scs
    INNER JOIN contracts c ON c.id = scs.contract_id
    WHERE c.supplier_bin <> ''
)
SELECT
    company_bin,
    LEAST(100, GREATEST(0, ROUND(AVG(score) * 0.6 + MAX(score) * 0.4)))::int AS risk_score,
    COUNT(*)::int AS suspicious_contracts_count,
    COUNT(*) FILTER (WHERE score >= 66)::int AS high_risk_contracts_count,
    COUNT(*) FILTER (WHERE score >= 31 AND score < 66)::int AS medium_risk_contracts_count,
    COUNT(*) FILTER (WHERE score < 31)::int AS low_risk_contracts_count
FROM risk_source
GROUP BY company_bin;

CREATE UNIQUE INDEX IF NOT EXISTS idx_mv_company_risk_bin ON mv_company_risk (company_bin);

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_company_risk_trend AS
WITH risk_source AS (
    SELECT
        c.customer_bin AS company_bin,
        sch.contract_id,
        sch.score,
        DATE_TRUNC('month', sch.calculated_at) AS period
    FROM suspicious_contract_score_history sch
    INNER JOIN contracts c ON c.id = sch.contract_id
    WHERE c.customer_bin <> ''
        AND sch.calculated_at >= DATE_TRUNC('month', NOW()) - INTERVAL '5 months'

    UNION

    SELECT
        c.supplier_bin AS company_bin,
        sch.contract_id,
        sch.score,
        DATE_TRUNC('month', sch.calculated_at) AS period
    FROM suspicious_contract_score_history sch
    INNER JOIN contracts c ON c.id = sch.contract_id
    WHERE c.supplier_bin <> ''
        AND sch.calculated_at >= DATE_TRUNC('month', NOW()) - INTERVAL '5 months'
)
SELECT
    company_bin,
    TO_CHAR(period, 'YYYY-MM') AS period,
    LEAST(100, GREATEST(0, ROUND(AVG(score) * 0.6 + MAX(score) * 0.4)))::int AS risk_score,
    COUNT(DISTINCT contract_id)::int AS contracts_count
FROM risk_source
GROUP BY company_bin, period;

CREATE UNIQUE INDEX IF NOT EXISTS idx_mv_company_risk_trend_company_period
    ON mv_company_risk_trend (company_bin, period);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_suspicious_customer_status_updated
    ON contracts (customer_bin, (COALESCE(last_update_date, crdate)) DESC, id)
    INCLUDE (ref_contract_status_id)
    WHERE customer_bin IS NOT NULL AND customer_bin <> '';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_suspicious_supplier_status_updated
    ON contracts (supplier_bin, (COALESCE(last_update_date, crdate)) DESC, id)
    INCLUDE (ref_contract_status_id)
    WHERE supplier_bin IS NOT NULL AND supplier_bin <> '';

-- +goose Down
-- +goose NO TRANSACTION

DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_suspicious_supplier_status_updated;
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_suspicious_customer_status_updated;
DROP MATERIALIZED VIEW IF EXISTS mv_company_risk_trend;
DROP MATERIALIZED VIEW IF EXISTS mv_company_risk;

CREATE MATERIALIZED VIEW mv_company_risk AS
SELECT
    company_bin,
    LEAST(
        100,
        GREATEST(
            0,
            ROUND(AVG(score) * 0.6 + MAX(score) * 0.4)
        )
    )::int AS risk_score
FROM (
    SELECT c.customer_bin AS company_bin, scs.contract_id, scs.score
    FROM suspicious_contract_scores scs
    INNER JOIN contracts c ON c.id = scs.contract_id
    WHERE c.customer_bin <> ''

    UNION

    SELECT c.supplier_bin AS company_bin, scs.contract_id, scs.score
    FROM suspicious_contract_scores scs
    INNER JOIN contracts c ON c.id = scs.contract_id
    WHERE c.supplier_bin <> ''
) risk_source
GROUP BY company_bin;

CREATE UNIQUE INDEX IF NOT EXISTS idx_mv_company_risk_bin ON mv_company_risk (company_bin);
