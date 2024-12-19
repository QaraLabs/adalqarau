-- +goose Up
-- +goose StatementBegin

CREATE INDEX IF NOT EXISTS idx_customer_supplier_pairs_is_deleted_hidden
ON public.customer_supplier_pairs (is_deleted, hidden);

CREATE INDEX IF NOT EXISTS idx_customer_supplier_pairs_customer_bin_supplier_bin
ON public.customer_supplier_pairs (customer_bin, supplier_bin, is_deleted, hidden);

CREATE INDEX IF NOT EXISTS idx_customer_supplier_pairs_inclusive
ON public.customer_supplier_pairs (is_deleted, hidden)
INCLUDE (customer_bin, supplier_bin, count, supplier_percentage, customer_percentage);

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_customer_supplier_pairs_is_deleted_hidden;
DROP INDEX IF EXISTS idx_customer_supplier_pairs_customer_bin_supplier_bin;
DROP INDEX IF EXISTS idx_customer_supplier_pairs_inclusive;

-- +goose StatementEnd
