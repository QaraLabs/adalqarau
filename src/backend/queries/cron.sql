-- name: TryAdvisoryLock :one
SELECT pg_try_advisory_lock($1);

-- name: ReleaseAdvisoryLock :one
SELECT pg_advisory_unlock($1);

-- name: TryAdvisoryXactLock :one
SELECT pg_try_advisory_xact_lock($1);

-- name: CreateTelemetryJobExecution :one
INSERT INTO job_telemetry (job_name, job_id, start_time, status, metadata, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, job_name, job_id, start_time, end_time, duration, status, error_message, metadata, created_at, updated_at;

-- name: UpdateTelemetryJobExecution :exec
UPDATE job_telemetry
SET end_time = $2, duration = $3, status = $4, error_message = $5, updated_at = $6
WHERE id = $1;

-- name: GetTelemetryJobMetrics :one
SELECT
    jt.job_name,
    MAX(jt.start_time)::timestamptz as last_run,
    MAX(CASE WHEN jt.status = 'completed' THEN jt.start_time END)::timestamptz as last_successful_run,
    MAX(CASE WHEN jt.status IN ('failed', 'timeout') THEN jt.start_time END)::timestamptz as last_failed_run,
    COUNT(*)::bigint as total_runs,
    COUNT(CASE WHEN jt.status = 'completed' THEN 1 END)::bigint as successful_runs,
    COUNT(CASE WHEN jt.status = 'failed' THEN 1 END)::bigint as failed_runs,
    COUNT(CASE WHEN jt.status = 'timeout' THEN 1 END)::bigint as timeout_runs,
    AVG(EXTRACT(EPOCH FROM jt.duration))::float8 as avg_duration_seconds,
    (SELECT jt_last.error_message FROM job_telemetry jt_last
     WHERE jt_last.job_name = $1 AND jt_last.status IN ('failed', 'timeout') AND jt_last.start_time >= $2
     ORDER BY jt_last.start_time DESC LIMIT 1) as last_error
FROM job_telemetry jt
WHERE jt.job_name = $1 AND jt.start_time >= $2
GROUP BY jt.job_name;

-- name: ListTelemetryJobMetrics :many
SELECT
    job_name,
    MAX(start_time)::timestamptz as last_run,
    MAX(CASE WHEN status = 'completed' THEN start_time END)::timestamptz as last_successful_run,
    MAX(CASE WHEN status IN ('failed', 'timeout') THEN start_time END)::timestamptz as last_failed_run,
    COUNT(*)::bigint as total_runs,
    COUNT(CASE WHEN status = 'completed' THEN 1 END)::bigint as successful_runs,
    COUNT(CASE WHEN status = 'failed' THEN 1 END)::bigint as failed_runs,
    COUNT(CASE WHEN status = 'timeout' THEN 1 END)::bigint as timeout_runs,
    AVG(EXTRACT(EPOCH FROM duration))::float8 as avg_duration_seconds
FROM job_telemetry
WHERE start_time >= $1
GROUP BY job_name
ORDER BY job_name;

-- name: GetTelemetryLastError :one
SELECT error_message
FROM job_telemetry
WHERE job_name = $1 AND status IN ('failed', 'timeout') AND start_time >= $2
ORDER BY start_time DESC
LIMIT 1;

-- name: CleanupOldTelemetryRecords :execrows
DELETE FROM job_telemetry WHERE created_at < $1;
