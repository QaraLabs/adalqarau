-- +goose NO TRANSACTION
-- +goose Up

DROP INDEX CONCURRENTLY IF EXISTS public.idx_unload_requests_creation_notification_queue;

CREATE INDEX CONCURRENTLY idx_unload_requests_creation_notification_queue
    ON public.unload_requests (created_at, id)
    WHERE created_notification_sent_at IS NULL;

-- +goose StatementBegin
DO $$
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
          AND index_class.relname = 'idx_unload_requests_creation_notification_queue'
          AND index_class.relkind = 'i'
          AND table_namespace.nspname = 'public'
          AND table_class.relname = 'unload_requests'
          AND access_method.amname = 'btree'
          AND index_catalog.indisvalid
          AND index_catalog.indisready
          AND NOT index_catalog.indisunique
          AND index_catalog.indnkeyatts = 2
          AND index_catalog.indnatts = 2
          AND index_catalog.indexprs IS NULL
          AND index_catalog.indpred IS NOT NULL
          AND pg_get_indexdef(index_catalog.indexrelid, 1, FALSE) = 'created_at'
          AND pg_get_indexdef(index_catalog.indexrelid, 2, FALSE) = 'id'
          AND LOWER(REGEXP_REPLACE(
              pg_get_expr(index_catalog.indpred, index_catalog.indrelid),
              '[[:space:]()]',
              '',
              'g'
          )) = 'created_notification_sent_atisnull'
    ) THEN
        RAISE EXCEPTION 'notification queue index is missing, invalid, unready, or has the wrong definition';
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down

DROP INDEX CONCURRENTLY IF EXISTS public.idx_unload_requests_creation_notification_queue;
