-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS customer_supplier_pairs (
  id SERIAL PRIMARY KEY,
  customer_bin TEXT,
  supplier_bin TEXT,
  count INTEGER,
  supplier_percentage NUMERIC,
  customer_percentage NUMERIC,
  is_deleted BOOLEAN DEFAULT false,
  hidden BOOLEAN DEFAULT false,
  UNIQUE(customer_bin, supplier_bin)
);
CREATE UNIQUE INDEX idx_customer_supplier_pairs_unique ON customer_supplier_pairs(customer_bin, supplier_bin);
CREATE INDEX idx_customer_supplier_pairs_is_deleted_hidden ON customer_supplier_pairs(is_deleted, hidden);
CREATE INDEX idx_common_pairs ON customer_supplier_pairs(customer_bin, supplier_bin, is_deleted, hidden);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_customer_supplier_pairs_unique;
DROP INDEX IF EXISTS idx_customer_supplier_pairs_is_deleted_hidden;
DROP INDEX IF EXISTS idx_common_pairs;
DROP TABLE IF EXISTS customer_supplier_pairs;
-- +goose StatementEnd
