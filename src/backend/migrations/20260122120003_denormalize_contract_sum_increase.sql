-- +goose Up
-- Add denormalized columns to avoid JOINs with contracts table
ALTER TABLE indicators.contract_sum_increase
    ADD COLUMN IF NOT EXISTS first_contract_sum NUMERIC,
    ADD COLUMN IF NOT EXISTS last_contract_sum NUMERIC,
    ADD COLUMN IF NOT EXISTS last_contract_date DATE;

-- Backfill data from contracts table
UPDATE indicators.contract_sum_increase csi
SET
    first_contract_sum = c_first.contract_sum,
    last_contract_sum = c_last.contract_sum,
    last_contract_date = c_last.crdate::date
FROM contracts c_first, contracts c_last
WHERE csi.first_id = c_first.id
  AND csi.last_id = c_last.id
  AND (csi.first_contract_sum IS NULL OR csi.last_contract_sum IS NULL);

-- +goose Down
ALTER TABLE indicators.contract_sum_increase
    DROP COLUMN IF EXISTS first_contract_sum,
    DROP COLUMN IF EXISTS last_contract_sum,
    DROP COLUMN IF EXISTS last_contract_date;
