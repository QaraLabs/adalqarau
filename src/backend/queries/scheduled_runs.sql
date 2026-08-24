-- name: EnqueueScheduledRun :exec
INSERT INTO scheduled_runs (job_name, scheduled_at, available_at, max_attempts)
VALUES (sqlc.arg('job_name'), sqlc.arg('scheduled_at'), NOW(), sqlc.arg('max_attempts'))
ON CONFLICT (job_name, scheduled_at) DO NOTHING;

-- name: GetCronJob :one
SELECT job_name, schedule, enabled, max_attempts, next_run_at, updated_at
FROM cron_jobs
WHERE job_name = sqlc.arg('job_name');

-- name: UpsertCronJob :exec
INSERT INTO cron_jobs (job_name, schedule, enabled, max_attempts, next_run_at)
VALUES (sqlc.arg('job_name'), sqlc.narg('schedule'), sqlc.arg('enabled'),
    sqlc.arg('max_attempts'), sqlc.narg('next_run_at'))
ON CONFLICT (job_name) DO UPDATE
SET schedule = EXCLUDED.schedule,
    enabled = EXCLUDED.enabled,
    max_attempts = EXCLUDED.max_attempts,
    next_run_at = EXCLUDED.next_run_at,
    updated_at = NOW();

-- name: UpdateCronJobNextRun :execrows
UPDATE cron_jobs
SET next_run_at = sqlc.arg('next_run_at'), updated_at = NOW()
WHERE job_name = sqlc.arg('job_name') AND enabled;

-- name: DisableMissingCronJobs :exec
UPDATE cron_jobs
SET enabled = false, next_run_at = NULL, updated_at = NOW()
WHERE NOT (job_name = ANY(sqlc.arg('job_names')::text[]));

-- name: RecordMissedCronRun :exec
INSERT INTO scheduled_runs (
    job_name, scheduled_at, available_at, status, attempts, max_attempts,
    last_error, finished_at
)
VALUES (
    sqlc.arg('job_name'), sqlc.arg('scheduled_at'), NOW(), 'failed',
    sqlc.arg('max_attempts'), sqlc.arg('max_attempts'),
    'scheduled occurrence was missed while cron scheduler was unavailable', NOW()
)
ON CONFLICT (job_name, scheduled_at) DO NOTHING;

-- name: UpsertOperationalProcessHeartbeat :exec
INSERT INTO operational_process_heartbeats (process_name, instance_id, heartbeat_at)
VALUES (sqlc.arg('process_name'), sqlc.arg('instance_id'), NOW())
ON CONFLICT (process_name) DO UPDATE
SET instance_id = EXCLUDED.instance_id, heartbeat_at = EXCLUDED.heartbeat_at;

-- name: ClaimScheduledRun :one
WITH exhausted AS (
    UPDATE scheduled_runs
    SET status = 'failed', lease_owner = NULL, lease_expires_at = NULL,
        finished_at = NOW(),
        last_error = COALESCE(last_error, 'lease expired after maximum attempts')
    WHERE status = 'running' AND attempts >= max_attempts
        AND lease_expires_at < NOW()
), picked AS (
    SELECT id
    FROM scheduled_runs
    WHERE attempts < max_attempts
        AND ((status = 'pending' AND available_at <= NOW())
            OR (status = 'running' AND lease_expires_at < NOW()))
    ORDER BY available_at, scheduled_at, id
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
UPDATE scheduled_runs run
SET status = 'running', attempts = attempts + 1, lease_owner = sqlc.arg('worker_id'),
    lease_expires_at = NOW() + make_interval(secs => sqlc.arg('lease_seconds')::int),
    heartbeat_at = NOW(), started_at = COALESCE(started_at, NOW()),
    last_error = NULL
FROM picked
WHERE run.id = picked.id
RETURNING run.id, run.job_name, run.attempts, run.max_attempts;

-- name: ExtendScheduledRunLease :execrows
UPDATE scheduled_runs
SET lease_expires_at = NOW() + make_interval(secs => sqlc.arg('lease_seconds')::int),
    heartbeat_at = NOW()
WHERE id = sqlc.arg('id') AND status = 'running'
    AND lease_owner = sqlc.arg('lease_owner') AND lease_expires_at >= NOW();

-- name: DeferScheduledRun :execrows
UPDATE scheduled_runs
SET status = 'pending',
    attempts = CASE WHEN attempts > 0 THEN attempts - 1 ELSE 0 END,
    lease_owner = NULL,
    lease_expires_at = NULL,
    heartbeat_at = NOW(),
    available_at = NOW() + make_interval(secs => sqlc.arg('delay_seconds')::int),
    last_error = NULL
WHERE id = sqlc.arg('id') AND status = 'running'
    AND lease_owner = sqlc.arg('lease_owner');

-- name: PermanentlyFailScheduledRun :execrows
UPDATE scheduled_runs
SET status = 'failed', attempts = max_attempts, lease_owner = NULL,
    lease_expires_at = NULL, heartbeat_at = NOW(), last_error = sqlc.arg('last_error'),
    finished_at = NOW()
WHERE id = sqlc.arg('id') AND status = 'running'
    AND lease_owner = sqlc.arg('lease_owner');

-- name: FinishScheduledRun :execrows
UPDATE scheduled_runs
SET status = CASE
        WHEN sqlc.arg('status')::text = 'failed' AND attempts < max_attempts THEN 'pending'
        ELSE sqlc.arg('status')::text
    END,
    available_at = CASE
        WHEN sqlc.arg('status')::text = 'failed' AND attempts < max_attempts
            THEN NOW() + make_interval(secs => sqlc.arg('retry_delay_seconds')::int)
        ELSE available_at
    END,
    lease_owner = NULL, lease_expires_at = NULL, heartbeat_at = NOW(),
    last_error = NULLIF(sqlc.arg('last_error')::text, ''),
    finished_at = CASE
        WHEN sqlc.arg('status')::text = 'completed' OR attempts >= max_attempts THEN NOW()
        ELSE NULL
    END
WHERE id = sqlc.arg('id') AND status = 'running'
    AND lease_owner = sqlc.arg('lease_owner') AND lease_expires_at >= NOW();

-- name: CountFreshOperationalProcessHeartbeats :one
SELECT COUNT(*)::int AS total,
    COUNT(*) FILTER (
        WHERE heartbeat_at >= NOW() - make_interval(secs => sqlc.arg('max_age_seconds')::int)
    )::int AS fresh
FROM operational_process_heartbeats
WHERE process_name = ANY(sqlc.arg('process_names')::text[]);
