-- +goose Up
-- +goose StatementBegin
CREATE TABLE
  IF NOT EXISTS customer_supplier_pairs (
    id SERIAL PRIMARY KEY,
    customer_bin TEXT NOT NULL,
    supplier_bin TEXT NOT NULL,
    status INTEGER NOT NULL DEFAULT 1,
    reason TEXT,
    count INTEGER DEFAULT 0,
    supplier_percentage NUMERIC DEFAULT 0,
    customer_percentage NUMERIC DEFAULT 0,
    region_id INT NOT NULL DEFAULT 0,
    "year" INT NOT NULL DEFAULT 0,
    UNIQUE (customer_bin, supplier_bin)
  );

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_unique ON customer_supplier_pairs (customer_bin, supplier_bin);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_customer_bin_supplier_bin ON customer_supplier_pairs (customer_bin, supplier_bin, status, hidden);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_inclusive ON customer_supplier_pairs (status, hidden) INCLUDE (
  customer_bin,
  supplier_bin,
  count,
  supplier_percentage,
  customer_percentage
);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_unique;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_customer_bin_supplier_bin;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_inclusive;

--
-- DROP TABLE IF EXISTS customer_supplier_pairs;
--
-- +goose StatementEnd
