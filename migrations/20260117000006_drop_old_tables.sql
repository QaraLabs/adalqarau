-- +goose Up
-- +goose StatementBegin

-- Drop old partnership tables from public schema
-- Data has been migrated to partnerships schema in migration 20260117000004

DROP TABLE IF EXISTS public.customer_supplier_pairs CASCADE;
DROP TABLE IF EXISTS public.frequent_cobidders CASCADE;
DROP TABLE IF EXISTS public.frequent_cobidders_3 CASCADE;
DROP TABLE IF EXISTS public.frequent_cobidders_4 CASCADE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Old tables cannot be restored automatically
-- Data was migrated to new tables in partnerships schema
-- To restore: recreate tables and migrate data back from partnerships schema
-- +goose StatementEnd
