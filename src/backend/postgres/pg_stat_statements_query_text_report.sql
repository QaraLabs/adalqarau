\set ON_ERROR_STOP on
\pset pager off
\pset null '<null>'
SET statement_timeout = '10s';
SET lock_timeout = '2s';

SELECT
    queryid,
    left(query, 300) AS normalized_query,
    calls,
    round(total_exec_time::numeric, 2) AS total_exec_ms,
    round(mean_exec_time::numeric, 2) AS mean_exec_ms,
    rows
FROM public.pg_stat_statements
WHERE dbid = (SELECT oid FROM pg_catalog.pg_database WHERE datname = current_database())
ORDER BY total_exec_time DESC
LIMIT 100;
