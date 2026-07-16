-- +goose NO TRANSACTION
-- +goose Up

DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_bin_pattern_retry;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_name_ru_search_retry;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_name_kk_trgm_retry;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_full_name_kk_trgm_retry;

-- +goose StatementBegin
DO $$
DECLARE
    cleanup_name text;
    index_name text;
BEGIN
    FOREACH index_name IN ARRAY ARRAY[
        'idx_company_bin_pattern',
        'idx_company_name_ru_search',
        'idx_company_name_kk_trgm',
        'idx_company_full_name_kk_trgm'
    ]
    LOOP
        cleanup_name := index_name || '_retry';
        IF EXISTS (
            SELECT 1
            FROM pg_catalog.pg_class index_class
            INNER JOIN pg_catalog.pg_namespace index_namespace
              ON index_namespace.oid = index_class.relnamespace
            INNER JOIN pg_catalog.pg_index index_catalog
              ON index_catalog.indexrelid = index_class.oid
            WHERE index_namespace.nspname = 'public'
              AND index_class.relname = index_name
              AND index_class.relkind = 'i'
              AND (NOT index_catalog.indisvalid OR NOT index_catalog.indisready)
        ) THEN
            EXECUTE format(
                'ALTER INDEX public.%I RENAME TO %I',
                index_name,
                cleanup_name
            );
        END IF;
    END LOOP;
END
$$;
-- +goose StatementEnd

DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_bin_pattern_retry;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_name_ru_search_retry;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_name_kk_trgm_retry;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_full_name_kk_trgm_retry;

CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_bin_pattern
    ON public.company (bin text_pattern_ops);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_name_ru_search
    ON public.company
    USING gin ((to_tsvector(
        'russian',
        COALESCE(name_ru, '') || ' ' || COALESCE(full_name_ru, '')
    )));

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_name_kk_trgm
    ON public.company
    USING gin ((COALESCE(name_kk, '')) gin_trgm_ops);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_full_name_kk_trgm
    ON public.company
    USING gin ((COALESCE(full_name_kk, '')) gin_trgm_ops);

-- +goose StatementBegin
DO $$
DECLARE
    expected record;
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_catalog.pg_extension extension_catalog
        INNER JOIN pg_catalog.pg_namespace extension_namespace
          ON extension_namespace.oid = extension_catalog.extnamespace
        WHERE extension_catalog.extname = 'pg_trgm'
          AND extension_namespace.nspname = 'public'
    ) THEN
        RAISE EXCEPTION 'pg_trgm must be installed in the public schema';
    END IF;

    FOR expected IN
        SELECT *
        FROM (VALUES
            (
                'idx_company_bin_pattern'::text,
                'btree'::text,
                'text_pattern_ops'::text,
                'bin'::text,
                false
            ),
            (
                'idx_company_name_ru_search'::text,
                'gin'::text,
                'tsvector_ops'::text,
                'to_tsvector(''russian''::regconfig, ((COALESCE(name_ru, ''''::text) || '' ''::text) || COALESCE(full_name_ru, ''''::text)))'::text,
                true
            ),
            (
                'idx_company_name_kk_trgm'::text,
                'gin'::text,
                'gin_trgm_ops'::text,
                'COALESCE(name_kk, ''''::text)'::text,
                true
            ),
            (
                'idx_company_full_name_kk_trgm'::text,
                'gin'::text,
                'gin_trgm_ops'::text,
                'COALESCE(full_name_kk, ''''::text)'::text,
                true
            )
        ) AS definitions(index_name, access_method, operator_class, key_definition, is_expression)
    LOOP
        IF NOT EXISTS (
            SELECT 1
            FROM pg_catalog.pg_class index_class
            INNER JOIN pg_catalog.pg_namespace index_namespace
              ON index_namespace.oid = index_class.relnamespace
            INNER JOIN pg_catalog.pg_index index_catalog
              ON index_catalog.indexrelid = index_class.oid
            INNER JOIN pg_catalog.pg_class table_class
              ON table_class.oid = index_catalog.indrelid
            INNER JOIN pg_catalog.pg_namespace table_namespace
              ON table_namespace.oid = table_class.relnamespace
            INNER JOIN pg_catalog.pg_am access_method
              ON access_method.oid = index_class.relam
            INNER JOIN pg_catalog.pg_opclass operator_class
              ON operator_class.oid = index_catalog.indclass[0]
            WHERE index_namespace.nspname = 'public'
              AND index_class.relname = expected.index_name
              AND index_class.relkind = 'i'
              AND table_namespace.nspname = 'public'
              AND table_class.relname = 'company'
              AND access_method.amname = expected.access_method
              AND operator_class.opcname = expected.operator_class
              AND index_catalog.indisvalid
              AND index_catalog.indisready
              AND NOT index_catalog.indisunique
              AND index_catalog.indnkeyatts = 1
              AND index_catalog.indnatts = 1
              AND index_catalog.indpred IS NULL
              AND (index_catalog.indexprs IS NOT NULL) = expected.is_expression
              AND pg_get_indexdef(index_catalog.indexrelid, 1, FALSE) = expected.key_definition
        ) THEN
            RAISE EXCEPTION '% is missing, invalid, unready, or has the wrong structural definition', expected.index_name;
        END IF;
    END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down

DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_full_name_kk_trgm;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_name_kk_trgm;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_name_ru_search;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_bin_pattern;
