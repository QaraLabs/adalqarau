-- +goose NO TRANSACTION
-- +goose Up

DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_risk_score_retry;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_count_csi_retry;

-- +goose StatementBegin
DO $$
DECLARE
    cleanup_name text;
    index_name text;
BEGIN
    FOREACH index_name IN ARRAY ARRAY[
        'idx_mv_company_risk_score',
        'idx_analytics_company_indicator_without_contract_sum_increase'
    ]
    LOOP
        cleanup_name := CASE index_name
            WHEN 'idx_mv_company_risk_score' THEN 'idx_company_risk_score_retry'
            ELSE 'idx_company_count_csi_retry'
        END;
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

DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_risk_score_retry;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_count_csi_retry;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_mv_company_risk_score
    ON public.mv_company_risk (risk_score DESC, company_bin)
    WHERE risk_score > 0;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_analytics_company_indicator_without_contract_sum_increase
    ON public.analytics_company_indicator_counts (
        ((
            COALESCE(partnership_intensity, 0)
            + COALESCE(accelerated_payments, 0)
            + COALESCE(super_dumping, 0)
            + COALESCE(minimal_dumping, 0)
            + COALESCE(joint_bidders, 0)
            + COALESCE(anomalous_prices, 0)
            + COALESCE(contract_fragmentation, 0)
        )) DESC,
        bin
    )
    WHERE (
        COALESCE(partnership_intensity, 0)
        + COALESCE(accelerated_payments, 0)
        + COALESCE(super_dumping, 0)
        + COALESCE(minimal_dumping, 0)
        + COALESCE(joint_bidders, 0)
        + COALESCE(anomalous_prices, 0)
        + COALESCE(contract_fragmentation, 0)
    ) > 0;

-- +goose StatementBegin
DO $$
DECLARE
    count_expression CONSTANT text := '(((((((COALESCE(partnership_intensity, 0) + COALESCE(accelerated_payments, 0)) + COALESCE(super_dumping, 0)) + COALESCE(minimal_dumping, 0)) + COALESCE(joint_bidders, 0)) + COALESCE(anomalous_prices, 0)) + COALESCE(contract_fragmentation, 0)))';
    count_predicate CONSTANT text := '(((((((COALESCE(partnership_intensity, 0) + COALESCE(accelerated_payments, 0)) + COALESCE(super_dumping, 0)) + COALESCE(minimal_dumping, 0)) + COALESCE(joint_bidders, 0)) + COALESCE(anomalous_prices, 0)) + COALESCE(contract_fragmentation, 0)) > 0)';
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
          AND index_class.relname = 'idx_mv_company_risk_score'
          AND index_class.relkind = 'i'
          AND table_namespace.nspname = 'public'
          AND table_class.relname = 'mv_company_risk'
          AND access_method.amname = 'btree'
          AND index_catalog.indisvalid
          AND index_catalog.indisready
          AND NOT index_catalog.indisunique
          AND index_catalog.indnkeyatts = 2
          AND index_catalog.indnatts = 2
          AND index_catalog.indexprs IS NULL
          AND index_catalog.indoption::text = '3 0'
          AND pg_get_indexdef(index_catalog.indexrelid, 1, FALSE) = 'risk_score'
          AND pg_get_indexdef(index_catalog.indexrelid, 2, FALSE) = 'company_bin'
          AND pg_get_expr(index_catalog.indpred, index_catalog.indrelid) = '(risk_score > 0)'
    ) THEN
        RAISE EXCEPTION 'company risk ordering index is missing, invalid, unready, or has the wrong structural definition';
    END IF;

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
          AND index_class.relname = 'idx_analytics_company_indicator_without_contract_sum_increase'
          AND index_class.relkind = 'i'
          AND table_namespace.nspname = 'public'
          AND table_class.relname = 'analytics_company_indicator_counts'
          AND access_method.amname = 'btree'
          AND index_catalog.indisvalid
          AND index_catalog.indisready
          AND NOT index_catalog.indisunique
          AND index_catalog.indnkeyatts = 2
          AND index_catalog.indnatts = 2
          AND index_catalog.indexprs IS NOT NULL
          AND index_catalog.indoption::text = '3 0'
          AND pg_get_indexdef(index_catalog.indexrelid, 1, FALSE) = count_expression
          AND pg_get_indexdef(index_catalog.indexrelid, 2, FALSE) = 'bin'
          AND pg_get_expr(index_catalog.indpred, index_catalog.indrelid) = count_predicate
    ) THEN
        RAISE EXCEPTION 'company count exclusion ordering index is missing, invalid, unready, or has the wrong structural definition';
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down

DROP INDEX CONCURRENTLY IF EXISTS public.idx_analytics_company_indicator_without_contract_sum_increase;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_mv_company_risk_score;
