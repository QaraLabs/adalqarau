-- +goose NO TRANSACTION
-- +goose Up

DROP INDEX CONCURRENTLY IF EXISTS public.idx_tender_participant_sync_pending_claim_retry;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_tender_participant_sync_error_claim_retry;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_tender_participant_sync_running_claim_retry;

-- +goose StatementBegin
DO $$
DECLARE
    cleanup_name text;
    index_name text;
BEGIN
    FOREACH index_name IN ARRAY ARRAY[
        'idx_tender_participant_sync_pending_claim',
        'idx_tender_participant_sync_error_claim',
        'idx_tender_participant_sync_running_claim'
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

DROP INDEX CONCURRENTLY IF EXISTS public.idx_tender_participant_sync_pending_claim_retry;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_tender_participant_sync_error_claim_retry;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_tender_participant_sync_running_claim_retry;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tender_participant_sync_pending_claim
    ON public.tender_participant_sync_queue (trd_buy_id)
    INCLUDE (leased_until)
    WHERE status = 'pending';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tender_participant_sync_error_claim
    ON public.tender_participant_sync_queue (trd_buy_id)
    INCLUDE (leased_until)
    WHERE status = 'error';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tender_participant_sync_running_claim
    ON public.tender_participant_sync_queue (trd_buy_id)
    INCLUDE (leased_until)
    WHERE status = 'running';

-- +goose StatementBegin
DO $$
DECLARE
    expected record;
BEGIN
    FOR expected IN
        SELECT *
        FROM (VALUES
            ('idx_tender_participant_sync_pending_claim'::text, 'pending'::text),
            ('idx_tender_participant_sync_error_claim'::text, 'error'::text),
            ('idx_tender_participant_sync_running_claim'::text, 'running'::text)
        ) AS definitions(index_name, queue_status)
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
            WHERE index_namespace.nspname = 'public'
              AND index_class.relname = expected.index_name
              AND index_class.relkind = 'i'
              AND table_namespace.nspname = 'public'
              AND table_class.relname = 'tender_participant_sync_queue'
              AND access_method.amname = 'btree'
              AND index_catalog.indisvalid
              AND index_catalog.indisready
              AND NOT index_catalog.indisunique
              AND index_catalog.indnkeyatts = 1
              AND index_catalog.indnatts = 2
              AND index_catalog.indexprs IS NULL
              AND index_catalog.indpred IS NOT NULL
              AND index_catalog.indoption::text = '0'
              AND pg_get_indexdef(index_catalog.indexrelid, 1, FALSE) = 'trd_buy_id'
              AND pg_get_indexdef(index_catalog.indexrelid, 2, FALSE) = 'leased_until'
              AND pg_get_expr(index_catalog.indpred, index_catalog.indrelid)
                  = format('(status = %L::text)', expected.queue_status)
        ) THEN
            RAISE EXCEPTION '% is missing, invalid, unready, or has the wrong structural definition', expected.index_name;
        END IF;
    END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down

DROP INDEX CONCURRENTLY IF EXISTS public.idx_tender_participant_sync_running_claim;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_tender_participant_sync_error_claim;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_tender_participant_sync_pending_claim;
