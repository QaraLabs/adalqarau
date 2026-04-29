-- +goose Up
-- +goose StatementBegin

ALTER TABLE analytics_company_indicator_counts
    ADD COLUMN IF NOT EXISTS joint_bidders_pairs INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS joint_bidders_triples INT NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS analytics_company_indicator_yearly_counts (
    bin VARCHAR(12) NOT NULL,
    year INT NOT NULL,
    contract_sum_increase INT NOT NULL DEFAULT 0,
    partnership_intensity INT NOT NULL DEFAULT 0,
    accelerated_payments INT NOT NULL DEFAULT 0,
    super_dumping INT NOT NULL DEFAULT 0,
    minimal_dumping INT NOT NULL DEFAULT 0,
    joint_bidders INT NOT NULL DEFAULT 0,
    joint_bidders_pairs INT NOT NULL DEFAULT 0,
    joint_bidders_triples INT NOT NULL DEFAULT 0,
    anomalous_prices INT NOT NULL DEFAULT 0,
    contract_fragmentation INT NOT NULL DEFAULT 0,
    total_count INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    PRIMARY KEY (bin, year)
);

CREATE INDEX IF NOT EXISTS idx_analytics_company_indicator_yearly_bin
    ON analytics_company_indicator_yearly_counts (bin, year DESC);

CREATE INDEX IF NOT EXISTS idx_analytics_company_indicator_yearly_total
    ON analytics_company_indicator_yearly_counts (year, total_count DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS analytics_company_indicator_yearly_counts;

ALTER TABLE analytics_company_indicator_counts
    DROP COLUMN IF EXISTS joint_bidders_pairs,
    DROP COLUMN IF EXISTS joint_bidders_triples;

-- +goose StatementEnd
