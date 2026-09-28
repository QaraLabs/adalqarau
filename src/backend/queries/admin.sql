-- name: GetAdminUnloadByID :one
SELECT id::bigint AS id, url, output_bucket, output_key
FROM unload_requests
WHERE id = sqlc.arg('id')::bigint
LIMIT 1;

-- name: DeleteAdminUnloadByID :one
WITH deleted AS (
    DELETE FROM unload_requests
    WHERE id = sqlc.arg('id')::bigint
    RETURNING id, output_bucket, output_key, staging_bucket, staging_key,
        publication_bucket, publication_key
), queued AS (
    INSERT INTO export_object_cleanup_queue (bucket, object_key)
    SELECT DISTINCT COALESCE(NULLIF(TRIM(objects.bucket), ''), sqlc.arg('default_bucket')::text),
        TRIM(objects.object_key)
    FROM deleted
    CROSS JOIN LATERAL (VALUES
        (output_bucket, output_key),
        (staging_bucket, staging_key),
        (publication_bucket, publication_key)
    ) AS objects(bucket, object_key)
    WHERE NULLIF(TRIM(objects.object_key), '') IS NOT NULL
    ON CONFLICT (bucket, object_key) DO NOTHING
    RETURNING id
)
SELECT deleted.id::bigint AS id
FROM deleted
CROSS JOIN (SELECT COUNT(*) FROM queued) AS queued_count;

-- name: GetAdminUnloads :many
SELECT id, author, status, indicator, url, output_bucket, output_key, created_at, updated_at,
    publication_bucket, publication_key, publication_cleanup_attempts, publication_cleanup_retry_not_before,
    (publication_key IS NOT NULL AND publication_cleanup_last_error IS NOT NULL) AS publication_reconciliation_failed
FROM unload_requests
WHERE (sqlc.narg('author')::text IS NULL
    OR author ILIKE '%' || sqlc.narg('author')::text || '%')
ORDER BY created_at DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count')::bigint;

-- name: CountAdminUnloads :one
SELECT COUNT(*)::bigint
FROM unload_requests
WHERE (sqlc.narg('author')::text IS NULL
    OR author ILIKE '%' || sqlc.narg('author')::text || '%');

-- name: DeleteAllExportsAndQueue :one
WITH deleted_unloads AS (
    DELETE FROM unload_requests
    RETURNING id, output_bucket, output_key, staging_bucket, staging_key,
        publication_bucket, publication_key
), deleted_reports AS (
    DELETE FROM company_reports
    RETURNING id, bucket, object_key
), queued AS (
    INSERT INTO export_object_cleanup_queue (bucket, object_key)
    SELECT DISTINCT COALESCE(NULLIF(TRIM(objects.bucket), ''), sqlc.arg('default_bucket')::text),
        TRIM(objects.object_key)
    FROM (
        SELECT output_bucket AS bucket, output_key AS object_key FROM deleted_unloads
        UNION ALL SELECT staging_bucket, staging_key FROM deleted_unloads
        UNION ALL SELECT publication_bucket, publication_key FROM deleted_unloads
        UNION ALL SELECT bucket, object_key FROM deleted_reports
    ) AS objects
    WHERE NULLIF(TRIM(objects.object_key), '') IS NOT NULL
    ON CONFLICT (bucket, object_key) DO NOTHING
    RETURNING id
)
SELECT (SELECT COUNT(*) FROM deleted_unloads)::bigint +
       (SELECT COUNT(*) FROM deleted_reports)::bigint +
       (SELECT COUNT(*) FROM queued)::bigint AS deleted_rows;

-- name: GetCompanyReportByID :one
SELECT id, bin, report_date, regions_scope, indicators_scope,
    bucket, object_key, created_by, created_at, updated_at, is_deleted
FROM company_reports
WHERE id = sqlc.arg('id')
LIMIT 1;

-- name: DeleteAdminCompanyReportByID :one
WITH deleted AS (
    DELETE FROM company_reports
    WHERE company_reports.id = sqlc.arg('id')
    RETURNING id, bucket, object_key
), queued AS (
    INSERT INTO export_object_cleanup_queue (bucket, object_key)
    SELECT COALESCE(NULLIF(TRIM(bucket), ''), sqlc.arg('default_bucket')::text), TRIM(object_key)
    FROM deleted
    WHERE NULLIF(TRIM(object_key), '') IS NOT NULL
    ON CONFLICT (bucket, object_key) DO NOTHING
    RETURNING id
)
SELECT deleted.id
FROM deleted
CROSS JOIN (SELECT COUNT(*) FROM queued) AS queued_count;

-- name: DeleteCompanyReportByID :one
DELETE FROM company_reports
WHERE id = sqlc.arg('id')
RETURNING id;

-- name: ListQueuedExportObjects :many
SELECT id, bucket, object_key
FROM export_object_cleanup_queue
ORDER BY id
LIMIT sqlc.arg('batch_size');

-- name: ClearQueuedExportObject :execrows
DELETE FROM export_object_cleanup_queue
WHERE id = sqlc.arg('id');

-- name: GetAdminCompanyReports :many
SELECT id, bin, report_date, regions_scope, indicators_scope,
    bucket, object_key, created_by, created_at, updated_at, is_deleted
FROM company_reports
WHERE (sqlc.narg('bin')::text IS NULL
    OR bin ILIKE '%' || sqlc.narg('bin')::text || '%')
    AND (sqlc.narg('is_deleted')::bool IS NULL OR is_deleted = sqlc.narg('is_deleted')::bool)
ORDER BY created_at DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count')::bigint;

-- name: CountAdminCompanyReports :one
SELECT COUNT(*)::bigint
FROM company_reports
WHERE (sqlc.narg('bin')::text IS NULL
    OR bin ILIKE '%' || sqlc.narg('bin')::text || '%')
    AND (sqlc.narg('is_deleted')::bool IS NULL OR is_deleted = sqlc.narg('is_deleted')::bool);

-- name: ListAdminScheduledRuns :many
SELECT id, job_name, scheduled_at, available_at, status, attempts, max_attempts,
    lease_owner, lease_expires_at, heartbeat_at, last_error, created_at,
    started_at, finished_at
FROM scheduled_runs
WHERE (sqlc.narg('job_name')::text IS NULL
        OR job_name = sqlc.narg('job_name')::text)
    AND (sqlc.narg('status')::text IS NULL
        OR status = sqlc.narg('status')::text)
ORDER BY scheduled_at DESC, id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count')::bigint;

-- name: ListAdminCronJobs :many
SELECT job.job_name, job.schedule, job.enabled, job.max_attempts,
    job.next_run_at, job.updated_at,
    COALESCE(last_run.id, 0) AS last_run_id,
    last_run.scheduled_at AS last_run_scheduled_at,
    COALESCE(last_run.status, '') AS last_run_status,
    COALESCE(last_run.attempts, 0) AS last_run_attempts,
    COALESCE(last_run.max_attempts, 0) AS last_run_max_attempts,
    last_run.last_error AS last_run_error,
    last_run.started_at AS last_run_started_at,
    last_run.finished_at AS last_run_finished_at
FROM cron_jobs job
LEFT JOIN LATERAL (
    SELECT run.id, run.scheduled_at, run.status, run.attempts, run.max_attempts, run.last_error,
        run.started_at, run.finished_at
    FROM scheduled_runs run
    WHERE run.job_name = job.job_name
    ORDER BY run.scheduled_at DESC, run.id DESC
    LIMIT 1
) last_run ON TRUE
WHERE job.enabled
ORDER BY job.job_name;

-- name: RunAdminCronJob :one
INSERT INTO scheduled_runs (job_name, scheduled_at, available_at, max_attempts)
SELECT job.job_name, NOW(), NOW(), job.max_attempts
FROM cron_jobs job
WHERE job.job_name = sqlc.arg('job_name') AND job.enabled
RETURNING scheduled_runs.id, scheduled_runs.job_name, scheduled_runs.scheduled_at,
    scheduled_runs.available_at, scheduled_runs.status, scheduled_runs.attempts,
    scheduled_runs.max_attempts, scheduled_runs.lease_owner,
    scheduled_runs.lease_expires_at, scheduled_runs.heartbeat_at,
    scheduled_runs.last_error, scheduled_runs.created_at,
    scheduled_runs.started_at, scheduled_runs.finished_at;

-- name: CountAdminScheduledRuns :one
SELECT COUNT(*)::bigint
FROM scheduled_runs
WHERE (sqlc.narg('job_name')::text IS NULL
        OR job_name = sqlc.narg('job_name')::text)
    AND (sqlc.narg('status')::text IS NULL
        OR status = sqlc.narg('status')::text);

-- name: RetryAdminScheduledRun :one
UPDATE scheduled_runs
SET status = 'pending', attempts = 0, available_at = NOW(), lease_owner = NULL,
    lease_expires_at = NULL, heartbeat_at = NULL, last_error = NULL,
    started_at = NULL, finished_at = NULL
WHERE id = sqlc.arg('id') AND status = 'failed'
RETURNING id, job_name, scheduled_at, available_at, status, attempts, max_attempts,
    lease_owner, lease_expires_at, heartbeat_at, last_error, created_at,
    started_at, finished_at;

-- name: GetAdminScheduledRunQueueHealth :one
SELECT
    COUNT(*) FILTER (WHERE status = 'pending')::bigint AS pending_count,
    COUNT(*) FILTER (WHERE status = 'failed')::bigint AS terminal_failure_count,
    (
        SELECT scheduled_at
        FROM scheduled_runs pending_run
        WHERE pending_run.status = 'pending'
        ORDER BY scheduled_at, id
        LIMIT 1
    ) AS oldest_pending_at
FROM scheduled_runs;

-- name: ListOperationalProcessHeartbeats :many
SELECT process_name, instance_id, heartbeat_at
FROM operational_process_heartbeats
ORDER BY process_name;
