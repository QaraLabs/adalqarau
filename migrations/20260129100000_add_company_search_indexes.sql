-- +goose Up
-- +goose NO TRANSACTION

-- Trigram index for fuzzy company name search (similar to GosZakup search behavior)
-- Enables ILIKE '%query%' and similarity() searches to be efficient
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_name_trgm
    ON company USING gin(name_ru gin_trgm_ops);

-- Trigram index on full_name_ru for comprehensive search
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_full_name_trgm
    ON company USING gin(full_name_ru gin_trgm_ops);

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_company_full_name_trgm;
DROP INDEX CONCURRENTLY IF EXISTS idx_company_name_trgm;
