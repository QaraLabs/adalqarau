-- +goose Up
-- +goose NO TRANSACTION
-- Performance indexes for indicators-by-year queries
-- These indexes optimize COUNT(*) GROUP BY year queries for visualization endpoints

-- Index for contract_sum_increase (status, year) WHERE hidden = false
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_sum_increase_year_status
ON indicators.contract_sum_increase(status, year) WHERE hidden = false;

-- Index for super_dumping (status, year) WHERE hidden = false
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_super_dumping_year_status
ON indicators.super_dumping(status, year) WHERE hidden = false;

-- Index for minimal_dumping (status, year) WHERE hidden = false
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_year_status
ON indicators.minimal_dumping(status, year) WHERE hidden = false;

-- Index for accelerated_payments (status, year) WHERE hidden = false
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_accelerated_payments_year_status
ON indicators.accelerated_payments(status, year) WHERE hidden = false;

-- Index for anomalous_prices (status, year) WHERE hidden = false
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_year_status
ON indicators.anomalous_prices(status, year) WHERE hidden = false;

-- Index for contract_fragmentation (status, year) WHERE hidden = false
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_fragmentation_year_status
ON indicators.contract_fragmentation(status, year) WHERE hidden = false;

-- Index for partnership_intensity_years (status, year) WHERE hidden = false
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_partnership_intensity_years_year_status
ON partnerships.partnership_intensity_years(status, year) WHERE hidden = false;

-- Index for joint_bidders_2_years (status, year) WHERE hidden = false
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_joint_bidders_2_years_year_status
ON partnerships.joint_bidders_2_years(status, year) WHERE hidden = false;

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_sum_increase_year_status;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_super_dumping_year_status;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_minimal_dumping_year_status;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_accelerated_payments_year_status;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_anomalous_prices_year_status;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_fragmentation_year_status;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_partnership_intensity_years_year_status;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_joint_bidders_2_years_year_status;
