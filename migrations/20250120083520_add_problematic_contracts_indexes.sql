-- +goose Up
-- +goose StatementBegin

-- Create composite index on customer_bin, supplier_bin, and is_deleted
CREATE INDEX IF NOT EXISTS idx_problematic_contracts_customer_supplier_bin
ON public.problematic_contracts (customer_bin, supplier_bin, is_deleted);

-- Create inclusive index on is_deleted with included columns
CREATE INDEX IF NOT EXISTS idx_problematic_contracts_inclusive
ON public.problematic_contracts (is_deleted)
INCLUDE (contract_number_sys, crdate, pay_date, pay_sum, customer_bin, supplier_bin);

-- Create index on is_deleted column
CREATE INDEX IF NOT EXISTS idx_problematic_contracts_is_deleted
ON public.problematic_contracts (is_deleted);

-- Create index on id column
CREATE INDEX IF NOT EXISTS idx_problematic_contracts_supplier_bin
ON public.problematic_contracts (id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop composite index on customer_bin, supplier_bin, and is_deleted
DROP INDEX IF EXISTS idx_problematic_contracts_customer_supplier_bin;

-- Drop inclusive index on is_deleted
DROP INDEX IF EXISTS idx_problematic_contracts_inclusive;

-- Drop index on is_deleted column
DROP INDEX IF EXISTS idx_problematic_contracts_is_deleted;

-- Drop index on id column
DROP INDEX IF EXISTS idx_problematic_contracts_supplier_bin;

-- +goose StatementEnd
