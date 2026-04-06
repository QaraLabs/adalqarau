-- +goose Up
-- +goose NO TRANSACTION

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_company_risk AS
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
    SELECT c.customer_bin AS company_bin, scs.score
    FROM suspicious_contract_scores scs
    INNER JOIN contracts c ON c.id = scs.contract_id
    WHERE c.customer_bin <> ''

    UNION ALL

    SELECT c.supplier_bin AS company_bin, scs.score
    FROM suspicious_contract_scores scs
    INNER JOIN contracts c ON c.id = scs.contract_id
    WHERE c.supplier_bin <> ''
) risk_source
GROUP BY company_bin;

CREATE UNIQUE INDEX IF NOT EXISTS idx_mv_company_risk_bin ON mv_company_risk (company_bin);

-- +goose Down
DROP MATERIALIZED VIEW IF EXISTS mv_company_risk;
