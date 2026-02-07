-- +goose Up
-- +goose StatementBegin

-- Recreate analytics_market_stats table for fast market statistics queries
CREATE TABLE IF NOT EXISTS analytics_market_stats (
    id SERIAL PRIMARY KEY,
    fin_year INT NOT NULL,
    contract_count BIGINT NOT NULL,
    unique_suppliers BIGINT NOT NULL,
    unique_customers BIGINT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_analytics_market_stats_year
ON analytics_market_stats (fin_year);

-- Populate analytics_market_stats from contracts table
INSERT INTO analytics_market_stats (fin_year, contract_count, unique_suppliers, unique_customers)
SELECT
    fin_year,
    COUNT(*) as contract_count,
    COUNT(DISTINCT supplier_bin) as unique_suppliers,
    COUNT(DISTINCT customer_bin) as unique_customers
FROM contracts
WHERE fin_year >= 2016 AND fin_year <= 2026
GROUP BY fin_year
ORDER BY fin_year
ON CONFLICT (fin_year) DO UPDATE SET
    contract_count = EXCLUDED.contract_count,
    unique_suppliers = EXCLUDED.unique_suppliers,
    unique_customers = EXCLUDED.unique_customers,
    updated_at = NOW();

-- Recreate analytics_tender_competition table for fast tender competition queries
CREATE TABLE IF NOT EXISTS analytics_tender_competition (
    id SERIAL PRIMARY KEY,
    exclude_direct_procurement BOOLEAN NOT NULL DEFAULT FALSE,
    fin_year INT NOT NULL,
    avg_participants NUMERIC(10,4) NOT NULL,
    total_tenders BIGINT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_analytics_tender_competition_unique
ON analytics_tender_competition (exclude_direct_procurement, fin_year);

-- Populate tender competition data for all tenders
INSERT INTO analytics_tender_competition (exclude_direct_procurement, fin_year, avg_participants, total_tenders)
SELECT
    FALSE as exclude_direct_procurement,
    c.fin_year,
    COALESCE(AVG(tp.participant_count), 1) as avg_participants,
    COUNT(DISTINCT c.trd_buy_number_anno) as total_tenders
FROM contracts c
LEFT JOIN (
    SELECT trd_buy_id, COUNT(*) as participant_count
    FROM tender_participants
    GROUP BY trd_buy_id
) tp ON c.trd_buy_id = tp.trd_buy_id
WHERE c.fin_year >= 2016 AND c.fin_year <= 2026
GROUP BY c.fin_year
ORDER BY c.fin_year
ON CONFLICT (exclude_direct_procurement, fin_year) DO UPDATE SET
    avg_participants = EXCLUDED.avg_participants,
    total_tenders = EXCLUDED.total_tenders,
    updated_at = NOW();

-- Populate tender competition data excluding direct procurement
INSERT INTO analytics_tender_competition (exclude_direct_procurement, fin_year, avg_participants, total_tenders)
SELECT
    TRUE as exclude_direct_procurement,
    c.fin_year,
    COALESCE(AVG(tp.participant_count), 1) as avg_participants,
    COUNT(DISTINCT c.trd_buy_number_anno) as total_tenders
FROM contracts c
LEFT JOIN (
    SELECT trd_buy_id, COUNT(*) as participant_count
    FROM tender_participants
    GROUP BY trd_buy_id
) tp ON c.trd_buy_id = tp.trd_buy_id
WHERE c.fin_year >= 2016 AND c.fin_year <= 2026
AND c.fakt_trade_name NOT IN (
    'Из одного источника по несостоявшимся закупкам',
    'Из одного источника по несостоявшимся закупкам не ГЗ',
    'Из одного источника путем прямого заключения договора',
    'Из одного источника путем прямого заключения договора (не ГЗ)',
    'Из одного источника путем прямого заключения договора по питанию обучающихся'
)
GROUP BY c.fin_year
ORDER BY c.fin_year
ON CONFLICT (exclude_direct_procurement, fin_year) DO UPDATE SET
    avg_participants = EXCLUDED.avg_participants,
    total_tenders = EXCLUDED.total_tenders,
    updated_at = NOW();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS analytics_tender_competition CASCADE;
DROP TABLE IF EXISTS analytics_market_stats CASCADE;
-- +goose StatementEnd
