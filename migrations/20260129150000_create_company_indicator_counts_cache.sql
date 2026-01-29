-- +goose Up
-- +goose StatementBegin

-- Cache table for pre-aggregated company indicator counts
-- Populated by cron job, used by SearchCompanies API for fast lookups
CREATE TABLE IF NOT EXISTS analytics_company_indicator_counts (
    bin VARCHAR(12) PRIMARY KEY,
    contract_sum_increase INT NOT NULL DEFAULT 0,
    partnership_intensity INT NOT NULL DEFAULT 0,
    accelerated_payments INT NOT NULL DEFAULT 0,
    super_dumping INT NOT NULL DEFAULT 0,
    minimal_dumping INT NOT NULL DEFAULT 0,
    joint_bidders INT NOT NULL DEFAULT 0,
    anomalous_prices INT NOT NULL DEFAULT 0,
    contract_fragmentation INT NOT NULL DEFAULT 0,
    total_count INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Index for sorting by total count (most common use case)
CREATE INDEX idx_analytics_company_indicator_total ON analytics_company_indicator_counts (total_count DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS analytics_company_indicator_counts;
-- +goose StatementEnd
