-- +goose Up
-- +goose NO TRANSACTION
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_bin ON company (bin);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_inclusive ON company (bin) INCLUDE (
  name_ru,
  full_name_ru,
  email,
  phone,
  website,
  country_code,
  qvazi,
  customer,
  organizer,
  mark_national_company,
  year,
  supplier,
  type_supplier,
  company_type
);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_company_bin;

DROP INDEX CONCURRENTLY IF EXISTS idx_company_inclusive;
