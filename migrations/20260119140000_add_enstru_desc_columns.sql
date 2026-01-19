-- +goose Up
ALTER TABLE indicators.contract_fragmentation
ADD COLUMN IF NOT EXISTS ref_enstru_desc TEXT,
ADD COLUMN IF NOT EXISTS ref_enstru_extra_desc TEXT;

-- +goose Down
ALTER TABLE indicators.contract_fragmentation
DROP COLUMN IF EXISTS ref_enstru_desc,
DROP COLUMN IF EXISTS ref_enstru_extra_desc;
