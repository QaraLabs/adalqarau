\set ON_ERROR_STOP on
\pset pager off
\pset null '<null>'
SET ROLE adalqarau_pg_observer;
SET statement_timeout = '10s';
SET lock_timeout = '2s';

\echo 'pg_stat_statements collection window'
SELECT
    stats_reset,
    dealloc,
    now() - stats_reset AS collection_age
FROM public.adalqarau_pg_stat_statements_info;

\echo 'query IDs by total execution time'
SELECT
    queryid,
    calls,
    round(total_exec_time::numeric, 2) AS total_exec_ms,
    round(mean_exec_time::numeric, 2) AS mean_exec_ms,
    rows,
    shared_blks_hit,
    shared_blks_read,
    temp_blks_written,
    pg_size_pretty(wal_bytes::bigint) AS wal
FROM public.adalqarau_pg_stat_statements
WHERE dbid = (SELECT oid FROM pg_catalog.pg_database WHERE datname = current_database())
ORDER BY total_exec_time DESC
LIMIT 100;

\echo 'frequently executed query IDs'
SELECT
    queryid,
    calls,
    round(total_exec_time::numeric, 2) AS total_exec_ms,
    round(mean_exec_time::numeric, 2) AS mean_exec_ms,
    rows
FROM public.adalqarau_pg_stat_statements
WHERE dbid = (SELECT oid FROM pg_catalog.pg_database WHERE datname = current_database())
ORDER BY calls DESC
LIMIT 100;

\echo 'query IDs by temporary writes'
SELECT
    queryid,
    calls,
    temp_blks_read,
    temp_blks_written,
    round(temp_blk_read_time::numeric, 2) AS temp_read_ms,
    round(temp_blk_write_time::numeric, 2) AS temp_write_ms,
    round(total_exec_time::numeric, 2) AS total_exec_ms
FROM public.adalqarau_pg_stat_statements
WHERE dbid = (SELECT oid FROM pg_catalog.pg_database WHERE datname = current_database())
ORDER BY temp_blks_written DESC, total_exec_time DESC
LIMIT 100;
