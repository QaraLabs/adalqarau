-- +goose Up
-- +goose StatementBegin

-- Add hidden column to all indicator tables in indicators schema
-- Using partial indexes for fast filtering of active (non-hidden) records

-- accelerated_payments
ALTER TABLE indicators.accelerated_payments ADD COLUMN IF NOT EXISTS hidden BOOLEAN NOT NULL DEFAULT false;
CREATE INDEX IF NOT EXISTS idx_accelerated_payments_active
    ON indicators.accelerated_payments (id) WHERE hidden = false;

-- anomalous_prices
ALTER TABLE indicators.anomalous_prices ADD COLUMN IF NOT EXISTS hidden BOOLEAN NOT NULL DEFAULT false;
CREATE INDEX IF NOT EXISTS idx_anomalous_prices_active
    ON indicators.anomalous_prices (id) WHERE hidden = false;

-- contract_fragmentation
ALTER TABLE indicators.contract_fragmentation ADD COLUMN IF NOT EXISTS hidden BOOLEAN NOT NULL DEFAULT false;
CREATE INDEX IF NOT EXISTS idx_contract_fragmentation_active
    ON indicators.contract_fragmentation (id) WHERE hidden = false;

-- contract_sum_increase (drop unused is_deleted, add hidden)
ALTER TABLE indicators.contract_sum_increase DROP COLUMN IF EXISTS is_deleted;
ALTER TABLE indicators.contract_sum_increase ADD COLUMN IF NOT EXISTS hidden BOOLEAN NOT NULL DEFAULT false;
CREATE INDEX IF NOT EXISTS idx_contract_sum_increase_active
    ON indicators.contract_sum_increase (id) WHERE hidden = false;

-- minimal_dumping
ALTER TABLE indicators.minimal_dumping ADD COLUMN IF NOT EXISTS hidden BOOLEAN NOT NULL DEFAULT false;
CREATE INDEX IF NOT EXISTS idx_minimal_dumping_active
    ON indicators.minimal_dumping (id) WHERE hidden = false;

-- super_dumping
ALTER TABLE indicators.super_dumping ADD COLUMN IF NOT EXISTS hidden BOOLEAN NOT NULL DEFAULT false;
CREATE INDEX IF NOT EXISTS idx_super_dumping_active
    ON indicators.super_dumping (id) WHERE hidden = false;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove indexes and hidden columns

DROP INDEX IF EXISTS indicators.idx_accelerated_payments_active;
ALTER TABLE indicators.accelerated_payments DROP COLUMN IF EXISTS hidden;

DROP INDEX IF EXISTS indicators.idx_anomalous_prices_active;
ALTER TABLE indicators.anomalous_prices DROP COLUMN IF EXISTS hidden;

DROP INDEX IF EXISTS indicators.idx_contract_fragmentation_active;
ALTER TABLE indicators.contract_fragmentation DROP COLUMN IF EXISTS hidden;

DROP INDEX IF EXISTS indicators.idx_contract_sum_increase_active;
ALTER TABLE indicators.contract_sum_increase DROP COLUMN IF EXISTS hidden;
ALTER TABLE indicators.contract_sum_increase ADD COLUMN IF NOT EXISTS is_deleted BOOLEAN DEFAULT false;

DROP INDEX IF EXISTS indicators.idx_minimal_dumping_active;
ALTER TABLE indicators.minimal_dumping DROP COLUMN IF EXISTS hidden;

DROP INDEX IF EXISTS indicators.idx_super_dumping_active;
ALTER TABLE indicators.super_dumping DROP COLUMN IF EXISTS hidden;

-- +goose StatementEnd
