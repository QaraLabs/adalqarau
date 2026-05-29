-- +goose Up
-- +goose StatementBegin

-- Analytics cache tables for pre-computed visualization data
-- These tables are populated by periodic cron jobs for fast API responses

-- Table for tender participant distribution (pie chart)
-- Stores both filtered and unfiltered variants
CREATE TABLE IF NOT EXISTS analytics_participant_distribution (
    id SERIAL PRIMARY KEY,
    exclude_direct_procurement BOOLEAN NOT NULL DEFAULT FALSE,
    participant_count INT NOT NULL,
    tender_count BIGINT NOT NULL,
    label VARCHAR(10) NOT NULL,
    total_tenders BIGINT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_analytics_participant_dist_unique
ON analytics_participant_distribution (exclude_direct_procurement, participant_count);

-- Table for tender competition by year (line chart)
-- Stores both filtered and unfiltered variants
CREATE TABLE IF NOT EXISTS analytics_tender_competition (
    id SERIAL PRIMARY KEY,
    exclude_direct_procurement BOOLEAN NOT NULL DEFAULT FALSE,
    fin_year INT NOT NULL,
    avg_participants NUMERIC(10,4) NOT NULL,
    total_tenders BIGINT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_analytics_tender_competition_unique
ON analytics_tender_competition (exclude_direct_procurement, fin_year);

-- Table for market statistics by year
CREATE TABLE IF NOT EXISTS analytics_market_stats (
    id SERIAL PRIMARY KEY,
    fin_year INT NOT NULL,
    contract_count BIGINT NOT NULL,
    unique_suppliers BIGINT NOT NULL,
    unique_customers BIGINT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_analytics_market_stats_year ON analytics_market_stats (fin_year);

-- Table for indicators by year (stacked area chart)
CREATE TABLE IF NOT EXISTS analytics_indicators_by_year (
    id SERIAL PRIMARY KEY,
    indicator VARCHAR(50) NOT NULL,
    label VARCHAR(100) NOT NULL,
    fin_year INT NOT NULL,
    pending_count BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_analytics_indicators_year_unique
ON analytics_indicators_by_year (indicator, fin_year);

-- Table for indicators by region (heatmap)
CREATE TABLE IF NOT EXISTS analytics_indicators_by_region (
    id SERIAL PRIMARY KEY,
    region_id INT NOT NULL,
    region_name VARCHAR(100) NOT NULL,
    indicator VARCHAR(50) NOT NULL,
    label VARCHAR(100) NOT NULL,
    pending_count BIGINT NOT NULL DEFAULT 0,
    total_contracts BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_analytics_indicators_region_unique
ON analytics_indicators_by_region (region_id, indicator);

-- Table for high-risk cobidders by year
CREATE TABLE IF NOT EXISTS analytics_high_risk_cobidders (
    id SERIAL PRIMARY KEY,
    participant_count INT NOT NULL DEFAULT 2, -- 2=pairs, 3=triples, 4=quadruples
    threshold NUMERIC(5,2) NOT NULL DEFAULT 70.0,
    fin_year INT NOT NULL,
    pair_count BIGINT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_analytics_cobidders_unique
ON analytics_high_risk_cobidders (participant_count, threshold, fin_year);

-- Table for partnership by trade method
CREATE TABLE IF NOT EXISTS analytics_partnership_by_trade_method (
    id SERIAL PRIMARY KEY,
    trade_method VARCHAR(200) NOT NULL,
    trade_method_kk VARCHAR(200) NOT NULL DEFAULT '',
    fin_year INT NOT NULL,
    pair_count BIGINT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_analytics_partnership_unique
ON analytics_partnership_by_trade_method (trade_method, fin_year);

-- Timestamp tracking table for cron job status
CREATE TABLE IF NOT EXISTS analytics_refresh_log (
    id SERIAL PRIMARY KEY,
    table_name VARCHAR(100) NOT NULL,
    started_at TIMESTAMP WITH TIME ZONE NOT NULL,
    completed_at TIMESTAMP WITH TIME ZONE,
    rows_affected BIGINT,
    status VARCHAR(20) NOT NULL DEFAULT 'running', -- running, completed, failed
    error_message TEXT
);

CREATE INDEX idx_analytics_refresh_log_table ON analytics_refresh_log (table_name, started_at DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS analytics_refresh_log;
DROP TABLE IF EXISTS analytics_partnership_by_trade_method;
DROP TABLE IF EXISTS analytics_high_risk_cobidders;
DROP TABLE IF EXISTS analytics_indicators_by_region;
DROP TABLE IF EXISTS analytics_indicators_by_year;
DROP TABLE IF EXISTS analytics_market_stats;
DROP TABLE IF EXISTS analytics_tender_competition;
DROP TABLE IF EXISTS analytics_participant_distribution;

-- +goose StatementEnd
