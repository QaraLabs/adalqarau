-- +goose Up
-- +goose NO TRANSACTION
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
    hidden BOOLEAN DEFAULT FALSE,
    UNIQUE (customer_bin, supplier_bin)
  );

-- +goose Down
DROP TABLE IF EXISTS customer_supplier_pairs;
