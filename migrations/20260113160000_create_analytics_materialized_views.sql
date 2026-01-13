-- +goose Up
-- +goose StatementBegin

-- Materialized view for tender competition by year
-- Pre-aggregates tender participant counts to avoid expensive JOINs
CREATE MATERIALIZED VIEW IF NOT EXISTS mv_tender_competition_by_year AS
SELECT
    c.fin_year,
    AVG(participant_count)::NUMERIC(10,2) as avg_participants,
    COUNT(DISTINCT tc.trd_buy_id) as total_tenders
FROM (
    SELECT
        trd_buy_id,
        COUNT(DISTINCT supplier_bin) as participant_count
    FROM tender_participants
    GROUP BY trd_buy_id
) tc
JOIN contracts c ON c.trd_buy_id = tc.trd_buy_id
WHERE c.fin_year >= 2016
GROUP BY c.fin_year
ORDER BY c.fin_year;

CREATE UNIQUE INDEX IF NOT EXISTS idx_mv_tender_competition_year ON mv_tender_competition_by_year (fin_year);

-- Materialized view for partnership by trade method
-- Pre-aggregates partnership counts grouped by trade method and year
CREATE MATERIALIZED VIEW IF NOT EXISTS mv_partnership_by_trade_method AS
SELECT
    c.fakt_trade_name as trade_method,
    csp.year,
    COUNT(DISTINCT csp.id) as pair_count
FROM customer_supplier_pairs csp
JOIN contracts c ON c.customer_bin = csp.customer_bin
    AND c.supplier_bin = csp.supplier_bin
    AND c.fin_year = csp.year
WHERE csp.status = 1
    AND csp.year >= 2016
    AND c.fakt_trade_name IS NOT NULL
    AND c.fakt_trade_name != ''
GROUP BY c.fakt_trade_name, csp.year
ORDER BY c.fakt_trade_name, csp.year;

CREATE INDEX IF NOT EXISTS idx_mv_partnership_trade_method ON mv_partnership_by_trade_method (trade_method);
CREATE INDEX IF NOT EXISTS idx_mv_partnership_year ON mv_partnership_by_trade_method (year);

-- Index for tender_participants to optimize COUNT DISTINCT queries
CREATE INDEX IF NOT EXISTS idx_tender_participants_trd_supplier
ON tender_participants (trd_buy_id, supplier_bin);

-- Index for contracts to optimize JOIN with fin_year filter
CREATE INDEX IF NOT EXISTS idx_contracts_trd_buy_fin_year
ON contracts (trd_buy_id, fin_year);

-- Index for contracts trade method analytics
CREATE INDEX IF NOT EXISTS idx_contracts_trade_method_analytics
ON contracts (fakt_trade_name, customer_bin, supplier_bin, fin_year)
WHERE fakt_trade_name IS NOT NULL AND fakt_trade_name != '';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP MATERIALIZED VIEW IF EXISTS mv_tender_competition_by_year;
DROP MATERIALIZED VIEW IF EXISTS mv_partnership_by_trade_method;
DROP INDEX IF EXISTS idx_tender_participants_trd_supplier;
DROP INDEX IF EXISTS idx_contracts_trd_buy_fin_year;
DROP INDEX IF EXISTS idx_contracts_trade_method_analytics;

-- +goose StatementEnd
