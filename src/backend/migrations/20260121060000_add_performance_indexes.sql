-- +goose Up
-- +goose NO TRANSACTION
-- Performance indexes for regional-trends and indicator queries
-- These indexes optimize COUNT(*) GROUP BY queries for visualization endpoints

-- Indexes for regional-trends (indicators by region_id + year + status)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_sum_increase_region_year_status
ON indicators.contract_sum_increase(region_id, year, status) WHERE hidden = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_fragmentation_region_year_status
ON indicators.contract_fragmentation(region_id, year, status) WHERE hidden = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_super_dumping_region_year_status
ON indicators.super_dumping(region_id, year, status) WHERE hidden = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_region_year_status
ON indicators.minimal_dumping(region_id, year, status) WHERE hidden = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_accelerated_payments_region_year_status
ON indicators.accelerated_payments(region_id, year, status) WHERE hidden = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_region_year_status
ON indicators.anomalous_prices(region_id, year, status) WHERE hidden = false;

-- Index for contracts by region + year (for regional trends)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_region_fin_year
ON contracts(region_id, fin_year);

-- Indexes for partnership_intensity
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_partnership_intensity_years_region_year_status
ON partnerships.partnership_intensity_years(region_id, year, status) WHERE hidden = false;

-- Indexes for contract_sum_increase JOINs (first_id and last_id lookups)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_sum_increase_first_id
ON indicators.contract_sum_increase(first_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_sum_increase_last_id
ON indicators.contract_sum_increase(last_id);

-- Indexes for joint_bidders (group sizes 2, 3, 4)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_joint_bidders_2_years_region_year_status
ON partnerships.joint_bidders_2_years(region_id, year, status) WHERE hidden = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_joint_bidders_3_years_region_year_status
ON partnerships.joint_bidders_3_years(region_id, year, status) WHERE hidden = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_joint_bidders_4_years_region_year_status
ON partnerships.joint_bidders_4_years(region_id, year, status) WHERE hidden = false;

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_sum_increase_region_year_status;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_fragmentation_region_year_status;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_super_dumping_region_year_status;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_minimal_dumping_region_year_status;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_accelerated_payments_region_year_status;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_anomalous_prices_region_year_status;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_contracts_region_fin_year;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_partnership_intensity_years_region_year_status;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_sum_increase_first_id;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_sum_increase_last_id;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_joint_bidders_2_years_region_year_status;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_joint_bidders_3_years_region_year_status;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_joint_bidders_4_years_region_year_status;
