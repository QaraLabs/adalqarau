-- +goose Up
-- Add last contract date to dumping indicators
ALTER TABLE indicators.super_dumping
    ADD COLUMN IF NOT EXISTS last_contract_date DATE;

ALTER TABLE indicators.minimal_dumping
    ADD COLUMN IF NOT EXISTS last_contract_date DATE;

-- Store contract chain data for contract_sum_increase
CREATE TABLE IF NOT EXISTS indicators.contract_sum_increase_contracts (
    root_id BIGINT NOT NULL,
    contract_id BIGINT NOT NULL,
    contract_sum NUMERIC,
    fakt_sum NUMERIC,
    parent_id BIGINT,
    customer_bin TEXT,
    supplier_bin TEXT,
    crdate TIMESTAMP,
    last_update_date TIMESTAMP,
    fin_year INT,
    PRIMARY KEY (root_id, contract_id)
);

-- Backfill last contract date for dumping indicators
UPDATE indicators.super_dumping sd
SET last_contract_date = c.crdate::date
FROM contracts c
WHERE sd.id = c.id
  AND sd.last_contract_date IS NULL;

UPDATE indicators.minimal_dumping md
SET last_contract_date = c.crdate::date
FROM contracts c
WHERE md.id = c.id
  AND md.last_contract_date IS NULL;

-- Backfill contract chains for existing contract_sum_increase entries
INSERT INTO indicators.contract_sum_increase_contracts (
    root_id,
    contract_id,
    contract_sum,
    fakt_sum,
    parent_id,
    customer_bin,
    supplier_bin,
    crdate,
    last_update_date,
    fin_year
)
SELECT
    c.root_id,
    c.id,
    c.contract_sum,
    c.fakt_sum,
    c.parent_id,
    c.customer_bin,
    c.supplier_bin,
    c.crdate,
    c.last_update_date,
    c.fin_year
FROM contracts c
WHERE c.root_id IN (
    SELECT DISTINCT first_id
    FROM indicators.contract_sum_increase
    WHERE hidden = false
)
ON CONFLICT (root_id, contract_id) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS indicators.contract_sum_increase_contracts;

ALTER TABLE indicators.super_dumping
    DROP COLUMN IF EXISTS last_contract_date;

ALTER TABLE indicators.minimal_dumping
    DROP COLUMN IF EXISTS last_contract_date;
