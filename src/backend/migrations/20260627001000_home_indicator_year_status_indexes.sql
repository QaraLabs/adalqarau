-- +goose Up
SET lock_timeout = '5s';
SET statement_timeout = '5min';

CREATE INDEX IF NOT EXISTS idx_accelerated_payments_year_status ON indicators.accelerated_payments (year, status) WHERE hidden = false;
CREATE INDEX IF NOT EXISTS idx_super_dumping_year_status ON indicators.super_dumping (year, status) WHERE hidden = false;
CREATE INDEX IF NOT EXISTS idx_minimal_dumping_year_status ON indicators.minimal_dumping (year, status) WHERE hidden = false;
CREATE INDEX IF NOT EXISTS idx_contract_sum_increase_year_status ON indicators.contract_sum_increase (year, status) WHERE hidden = false;
CREATE INDEX IF NOT EXISTS idx_contract_fragmentation_year_status ON indicators.contract_fragmentation (year, status) WHERE hidden = false;
CREATE INDEX IF NOT EXISTS idx_anomalous_prices_year_status ON indicators.anomalous_prices (year, status) WHERE hidden = false;
CREATE INDEX IF NOT EXISTS idx_partnership_intensity_years_year_status ON partnerships.partnership_intensity_years (year, status) WHERE hidden = false;

-- +goose Down
DROP INDEX IF EXISTS partnerships.idx_partnership_intensity_years_year_status;
DROP INDEX IF EXISTS indicators.idx_anomalous_prices_year_status;
DROP INDEX IF EXISTS indicators.idx_contract_fragmentation_year_status;
DROP INDEX IF EXISTS indicators.idx_contract_sum_increase_year_status;
DROP INDEX IF EXISTS indicators.idx_minimal_dumping_year_status;
DROP INDEX IF EXISTS indicators.idx_super_dumping_year_status;
DROP INDEX IF EXISTS indicators.idx_accelerated_payments_year_status;
