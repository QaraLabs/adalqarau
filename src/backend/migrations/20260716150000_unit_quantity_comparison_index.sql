-- +goose NO TRANSACTION
-- +goose Up

DROP INDEX CONCURRENTLY IF EXISTS public.idx_contract_plans_unit_quantity_comparison_retry;

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM pg_catalog.pg_class index_class
        INNER JOIN pg_catalog.pg_namespace index_namespace
          ON index_namespace.oid = index_class.relnamespace
        INNER JOIN pg_catalog.pg_index index_catalog
          ON index_catalog.indexrelid = index_class.oid
        WHERE index_namespace.nspname = 'public'
          AND index_class.relname = 'idx_contract_plans_unit_quantity_comparison'
          AND index_class.relkind = 'i'
          AND (NOT index_catalog.indisvalid OR NOT index_catalog.indisready)
    ) THEN
        ALTER INDEX public.idx_contract_plans_unit_quantity_comparison
            RENAME TO idx_contract_plans_unit_quantity_comparison_retry;
    END IF;
END
$$;
-- +goose StatementEnd

DROP INDEX CONCURRENTLY IF EXISTS public.idx_contract_plans_unit_quantity_comparison_retry;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_plans_unit_quantity_comparison
    ON public.contract_plans (
        ref_enstru_code,
        ref_units_code,
        ((
            COALESCE(
                NULLIF(amount, 0),
                NULLIF(sum1, 0),
                price * count::numeric,
                0
            ) / NULLIF(count::numeric, 0)
        )::double precision) DESC,
        id,
        contract_id
    )
    WHERE ref_enstru_code IS NOT NULL
        AND ref_units_code IS NOT NULL
        AND COALESCE(is_deleted, 0) = 0
        AND COALESCE(is_active, 1) <> 0
        AND count IS NOT NULL
        AND count > 0
        AND COALESCE(
            NULLIF(amount, 0),
            NULLIF(sum1, 0),
            price * count::numeric,
            0
        ) > 0;

-- +goose StatementBegin
DO $$
DECLARE
    unit_price_expression CONSTANT text := '(((COALESCE(NULLIF(amount, (0)::numeric), NULLIF(sum1, (0)::numeric), (price * (count)::numeric), (0)::numeric) / NULLIF((count)::numeric, (0)::numeric)))::double precision)';
    comparison_predicate CONSTANT text := '((ref_enstru_code IS NOT NULL) AND (ref_units_code IS NOT NULL) AND (COALESCE(is_deleted, 0) = 0) AND (COALESCE(is_active, 1) <> 0) AND (count IS NOT NULL) AND (count > (0)::double precision) AND (COALESCE(NULLIF(amount, (0)::numeric), NULLIF(sum1, (0)::numeric), (price * (count)::numeric), (0)::numeric) > (0)::numeric))';
BEGIN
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
        WHERE index_namespace.nspname = 'public'
          AND index_class.relname = 'idx_contract_plans_unit_quantity_comparison'
          AND index_class.relkind = 'i'
          AND table_namespace.nspname = 'public'
          AND table_class.relname = 'contract_plans'
          AND access_method.amname = 'btree'
          AND index_catalog.indisvalid
          AND index_catalog.indisready
          AND NOT index_catalog.indisunique
          AND index_catalog.indnkeyatts = 5
          AND index_catalog.indnatts = 5
          AND index_catalog.indexprs IS NOT NULL
          AND index_catalog.indpred IS NOT NULL
          AND index_catalog.indoption::text = '0 0 3 0 0'
          AND pg_get_indexdef(index_catalog.indexrelid, 1, FALSE) = 'ref_enstru_code'
          AND pg_get_indexdef(index_catalog.indexrelid, 2, FALSE) = 'ref_units_code'
          AND pg_get_indexdef(index_catalog.indexrelid, 3, FALSE) = unit_price_expression
          AND pg_get_indexdef(index_catalog.indexrelid, 4, FALSE) = 'id'
          AND pg_get_indexdef(index_catalog.indexrelid, 5, FALSE) = 'contract_id'
          AND pg_get_expr(index_catalog.indpred, index_catalog.indrelid) = comparison_predicate
    ) THEN
        RAISE EXCEPTION 'unit quantity comparison index is missing, invalid, unready, or has the wrong structural definition';
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down

DROP INDEX CONCURRENTLY IF EXISTS public.idx_contract_plans_unit_quantity_comparison;
