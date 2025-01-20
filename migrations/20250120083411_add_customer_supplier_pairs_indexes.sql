-- +goose Up
-- +goose StatementBegin

-- Create a composite index on customer_bin, supplier_bin, is_deleted, and hidden
CREATE INDEX IF NOT EXISTS idx_common_pairs
ON public.customer_supplier_pairs (customer_bin, supplier_bin, is_deleted, hidden);

-- Create a composite index on customer_bin, supplier_bin, is_deleted, and hidden
CREATE INDEX IF NOT EXISTS idx_customer_supplier_pairs_customer_bin_supplier_bin
ON public.customer_supplier_pairs (customer_bin, supplier_bin, is_deleted, hidden);

-- Create an inclusive index on is_deleted and hidden, including additional columns
CREATE INDEX IF NOT EXISTS idx_customer_supplier_pairs_inclusive
ON public.customer_supplier_pairs (is_deleted, hidden)
INCLUDE (customer_bin, supplier_bin, count, supplier_percentage, customer_percentage);

-- Create a composite index on is_deleted and hidden
CREATE INDEX IF NOT EXISTS idx_customer_supplier_pairs_is_deleted_hidden
ON public.customer_supplier_pairs (is_deleted, hidden);

-- Create a unique index on customer_bin and supplier_bin
CREATE UNIQUE INDEX IF NOT EXISTS idx_customer_supplier_pairs_unique
ON public.customer_supplier_pairs (customer_bin, supplier_bin);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop the composite index on customer_bin, supplier_bin, is_deleted, and hidden
DROP INDEX IF EXISTS idx_common_pairs;

-- Drop the composite index on customer_bin, supplier_bin, is_deleted, and hidden
DROP INDEX IF EXISTS idx_customer_supplier_pairs_customer_bin_supplier_bin;

-- Drop the inclusive index on is_deleted and hidden
DROP INDEX IF EXISTS idx_customer_supplier_pairs_inclusive;

-- Drop the composite index on is_deleted and hidden
DROP INDEX IF EXISTS idx_customer_supplier_pairs_is_deleted_hidden;

-- Drop the unique index on customer_bin and supplier_bin
DROP INDEX IF EXISTS idx_customer_supplier_pairs_unique;

-- +goose StatementEnd
