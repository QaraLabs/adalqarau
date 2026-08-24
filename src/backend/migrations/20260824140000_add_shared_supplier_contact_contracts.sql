-- +goose Up
SET LOCAL lock_timeout = '5s';

ALTER TABLE indicators.shared_supplier_contact_dimensions
    ADD COLUMN IF NOT EXISTS contract_ids BIGINT[] NOT NULL DEFAULT '{}';

-- The scheduled shared-contact refresh fills existing rows through its normal upsert.
-- Avoid a deploy-time scan and update across the contracts table.

-- +goose Down
ALTER TABLE indicators.shared_supplier_contact_dimensions
    DROP COLUMN IF EXISTS contract_ids;
