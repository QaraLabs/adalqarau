-- +goose Up
SET lock_timeout = '5s';
SET statement_timeout = '5min';

CREATE INDEX IF NOT EXISTS idx_accelerated_payments_assigned_tasks ON indicators.accelerated_payments (assigned_to, status, region_id, year) WHERE hidden = false;
CREATE INDEX IF NOT EXISTS idx_super_dumping_assigned_tasks ON indicators.super_dumping (assigned_to, status, region_id, year) WHERE hidden = false;
CREATE INDEX IF NOT EXISTS idx_minimal_dumping_assigned_tasks ON indicators.minimal_dumping (assigned_to, status, region_id, year) WHERE hidden = false;
CREATE INDEX IF NOT EXISTS idx_contract_sum_increase_assigned_tasks ON indicators.contract_sum_increase (assigned_to, status, region_id, year) WHERE hidden = false;
CREATE INDEX IF NOT EXISTS idx_contract_fragmentation_assigned_tasks ON indicators.contract_fragmentation (assigned_to, status, region_id, year) WHERE hidden = false;
CREATE INDEX IF NOT EXISTS idx_anomalous_prices_assigned_tasks ON indicators.anomalous_prices (assigned_to, status, region_id, year) WHERE hidden = false;
CREATE INDEX IF NOT EXISTS idx_partnership_intensity_years_assigned_tasks ON partnerships.partnership_intensity_years (assigned_to, status, region_id, year) WHERE hidden = false;
CREATE INDEX IF NOT EXISTS idx_joint_bidders_2_years_assigned_tasks ON partnerships.joint_bidders_2_years (assigned_to, status, region_id, year) WHERE hidden = false;

-- +goose Down
DROP INDEX IF EXISTS partnerships.idx_joint_bidders_2_years_assigned_tasks;
DROP INDEX IF EXISTS partnerships.idx_partnership_intensity_years_assigned_tasks;
DROP INDEX IF EXISTS indicators.idx_anomalous_prices_assigned_tasks;
DROP INDEX IF EXISTS indicators.idx_contract_fragmentation_assigned_tasks;
DROP INDEX IF EXISTS indicators.idx_contract_sum_increase_assigned_tasks;
DROP INDEX IF EXISTS indicators.idx_minimal_dumping_assigned_tasks;
DROP INDEX IF EXISTS indicators.idx_super_dumping_assigned_tasks;
DROP INDEX IF EXISTS indicators.idx_accelerated_payments_assigned_tasks;
