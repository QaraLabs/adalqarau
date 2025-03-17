-- +goose Up
-- +goose StatementBegin
ALTER TABLE customer_supplier_pairs
  DROP COLUMN IF EXISTS is_deleted,
  ADD COLUMN status INTEGER NOT NULL DEFAULT 1,
  ADD COLUMN reason TEXT;

ALTER TABLE contract_diffs
  DROP COLUMN IF EXISTS is_deleted,
  ADD COLUMN status INTEGER NOT NULL DEFAULT 1,
  ADD COLUMN reason TEXT;

ALTER TABLE problematic_contracts
  DROP COLUMN IF EXISTS is_deleted,
  ADD COLUMN status INTEGER NOT NULL DEFAULT 1,
  ADD COLUMN reason TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE problematic_contracts
  DROP COLUMN reason,
  DROP COLUMN status,
  ADD COLUMN is_deleted BOOLEAN;

ALTER TABLE contract_diffs
  DROP COLUMN reason,
  DROP COLUMN status,
  ADD COLUMN is_deleted BOOLEAN;

ALTER TABLE customer_supplier_pairs
  DROP COLUMN reason,
  DROP COLUMN status,
  ADD COLUMN is_deleted BOOLEAN;
-- +goose StatementEnd
