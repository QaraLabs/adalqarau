-- +goose Up

CREATE EXTENSION IF NOT EXISTS pg_stat_statements WITH SCHEMA public;

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_catalog.pg_extension extension_catalog
        INNER JOIN pg_catalog.pg_namespace extension_namespace
          ON extension_namespace.oid = extension_catalog.extnamespace
        WHERE extension_catalog.extname = 'pg_stat_statements'
          AND extension_namespace.nspname = 'public'
    ) THEN
        RAISE EXCEPTION 'pg_stat_statements must be installed in the public schema';
    END IF;

    PERFORM queryid FROM public.pg_stat_statements LIMIT 1;
    PERFORM stats_reset FROM public.pg_stat_statements_info;

    IF NOT EXISTS (
        SELECT 1
        FROM pg_catalog.pg_roles
        WHERE rolname = 'adalqarau_pg_observer'
    ) THEN
        CREATE ROLE adalqarau_pg_observer
            NOLOGIN
            NOSUPERUSER
            NOCREATEDB
            NOCREATEROLE
            NOINHERIT
            NOREPLICATION
            NOBYPASSRLS;
    END IF;
END
$$;
-- +goose StatementEnd

ALTER ROLE adalqarau_pg_observer
    NOLOGIN
    NOSUPERUSER
    NOCREATEDB
    NOCREATEROLE
    NOINHERIT
    NOREPLICATION
    NOBYPASSRLS;
REVOKE pg_read_all_stats FROM adalqarau_pg_observer;

CREATE OR REPLACE VIEW public.adalqarau_pg_stat_statements AS
SELECT
    dbid,
    queryid,
    calls,
    total_exec_time,
    mean_exec_time,
    rows,
    shared_blks_hit,
    shared_blks_read,
    temp_blks_read,
    temp_blks_written,
    temp_blk_read_time,
    temp_blk_write_time,
    wal_bytes
FROM public.pg_stat_statements;

CREATE OR REPLACE VIEW public.adalqarau_pg_stat_statements_info AS
SELECT
    stats_reset,
    dealloc
FROM public.pg_stat_statements_info;

REVOKE ALL ON public.pg_stat_statements FROM PUBLIC;
REVOKE ALL ON public.pg_stat_statements_info FROM PUBLIC;
REVOKE ALL ON public.adalqarau_pg_stat_statements FROM PUBLIC;
REVOKE ALL ON public.adalqarau_pg_stat_statements_info FROM PUBLIC;
GRANT SELECT ON public.pg_stat_statements TO pg_read_all_stats;
GRANT SELECT ON public.pg_stat_statements_info TO pg_read_all_stats;
GRANT SELECT ON public.adalqarau_pg_stat_statements TO adalqarau_pg_observer;
GRANT SELECT ON public.adalqarau_pg_stat_statements_info TO adalqarau_pg_observer;

-- +goose Down

-- Intentionally forward-only: removing shared observability objects or the cluster
-- role during workload rollback could break active evidence collection. Repair a
-- failed rollout with a later migration; this Down remains a documented no-op.
SELECT 1;
