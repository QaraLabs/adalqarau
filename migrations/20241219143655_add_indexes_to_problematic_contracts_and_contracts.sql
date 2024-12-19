-- +goose Up
-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_problematic_contracts_is_deleted
ON public.problematic_contracts (is_deleted);

CREATE INDEX IF NOT EXISTS idx_problematic_contracts_customer_supplier_bin
ON public.problematic_contracts (customer_bin, supplier_bin, is_deleted);

CREATE INDEX IF NOT EXISTS idx_problematic_contracts_inclusive
ON public.problematic_contracts (is_deleted)
INCLUDE (contract_number_sys, crdate, pay_date, pay_sum, customer_bin, supplier_bin);

CREATE INDEX IF NOT EXISTS idx_suppliers_bin
ON public.suppliers (bin);

CREATE INDEX IF NOT EXISTS idx_suppliers_inclusive
ON public.suppliers (bin)
INCLUDE (name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer, mark_national_company, year, supplier, type_supplier);

CREATE INDEX IF NOT EXISTS idx_customers_bin
ON public.customers (bin);

CREATE INDEX IF NOT EXISTS idx_customers_inclusive
ON public.customers (bin)
INCLUDE (name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer, mark_national_company, year, supplier, type_supplier);

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_problematic_contracts_is_deleted;
DROP INDEX IF EXISTS idx_problematic_contracts_customer_supplier_bin;
DROP INDEX IF EXISTS idx_problematic_contracts_inclusive;

DROP INDEX IF EXISTS idx_suppliers_bin;
DROP INDEX IF EXISTS idx_suppliers_inclusive;

DROP INDEX IF EXISTS idx_customers_bin;
DROP INDEX IF EXISTS idx_customers_inclusive;

-- +goose StatementEnd
