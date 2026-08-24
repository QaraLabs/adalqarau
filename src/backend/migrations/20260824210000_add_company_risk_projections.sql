-- +goose Up
SET LOCAL statement_timeout = '45min';

CREATE TABLE IF NOT EXISTS analytics_company_risk_yearly (
    bin TEXT NOT NULL,
    year INTEGER NOT NULL CHECK (year > 0),
    risk_score INTEGER NOT NULL CHECK (risk_score BETWEEN 0 AND 100),
    suspicious_contracts_count INTEGER NOT NULL CHECK (suspicious_contracts_count >= 0),
    high_risk_contracts_count INTEGER NOT NULL CHECK (high_risk_contracts_count >= 0),
    medium_risk_contracts_count INTEGER NOT NULL CHECK (medium_risk_contracts_count >= 0),
    low_risk_contracts_count INTEGER NOT NULL CHECK (low_risk_contracts_count >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (bin, year)
);

CREATE TABLE IF NOT EXISTS analytics_company_risk_monthly (
    bin TEXT NOT NULL,
    year INTEGER NOT NULL CHECK (year > 0),
    period DATE NOT NULL,
    risk_score INTEGER NOT NULL CHECK (risk_score BETWEEN 0 AND 100),
    contracts_count INTEGER NOT NULL CHECK (contracts_count >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (bin, year, period)
);

INSERT INTO analytics_company_risk_yearly (
    bin,
    year,
    risk_score,
    suspicious_contracts_count,
    high_risk_contracts_count,
    medium_risk_contracts_count,
    low_risk_contracts_count,
    updated_at
)
SELECT
    role.bin,
    contract.fin_year,
    LEAST(100, GREATEST(0, ROUND(AVG(score.score) * 0.6 + MAX(score.score) * 0.4)))::int,
    COUNT(*)::int,
    COUNT(*) FILTER (WHERE score.score >= 66)::int,
    COUNT(*) FILTER (WHERE score.score >= 31 AND score.score < 66)::int,
    COUNT(*) FILTER (WHERE score.score < 31)::int,
    NOW()
FROM suspicious_contract_scores AS score
INNER JOIN contracts AS contract ON contract.id = score.contract_id
CROSS JOIN LATERAL (
    SELECT DISTINCT participant.bin
    FROM unnest(ARRAY[contract.customer_bin, contract.supplier_bin]) AS participant(bin)
    WHERE participant.bin <> ''
) AS role
WHERE contract.fin_year > 0
GROUP BY role.bin, contract.fin_year
ON CONFLICT (bin, year) DO UPDATE SET
    risk_score = EXCLUDED.risk_score,
    suspicious_contracts_count = EXCLUDED.suspicious_contracts_count,
    high_risk_contracts_count = EXCLUDED.high_risk_contracts_count,
    medium_risk_contracts_count = EXCLUDED.medium_risk_contracts_count,
    low_risk_contracts_count = EXCLUDED.low_risk_contracts_count,
    updated_at = EXCLUDED.updated_at;

INSERT INTO analytics_company_risk_monthly (
    bin,
    year,
    period,
    risk_score,
    contracts_count,
    updated_at
)
SELECT
    role.bin,
    contract.fin_year,
    DATE_TRUNC('month', score.calculated_at)::date,
    LEAST(100, GREATEST(0, ROUND(AVG(score.score) * 0.6 + MAX(score.score) * 0.4)))::int,
    COUNT(DISTINCT score.contract_id)::int,
    NOW()
FROM suspicious_contract_score_history AS score
INNER JOIN contracts AS contract ON contract.id = score.contract_id
CROSS JOIN LATERAL (
    SELECT DISTINCT participant.bin
    FROM unnest(ARRAY[contract.customer_bin, contract.supplier_bin]) AS participant(bin)
    WHERE participant.bin <> ''
) AS role
WHERE contract.fin_year > 0
GROUP BY role.bin, contract.fin_year, DATE_TRUNC('month', score.calculated_at)
ON CONFLICT (bin, year, period) DO UPDATE SET
    risk_score = EXCLUDED.risk_score,
    contracts_count = EXCLUDED.contracts_count,
    updated_at = EXCLUDED.updated_at;

-- +goose Down
DROP TABLE IF EXISTS analytics_company_risk_monthly;
DROP TABLE IF EXISTS analytics_company_risk_yearly;
