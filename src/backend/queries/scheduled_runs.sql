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

-- name: UpdateCronJobsNextRun :execrows
UPDATE cron_jobs
SET next_run_at = sqlc.arg('next_run_at'), updated_at = NOW()
WHERE job_name = ANY(sqlc.arg('job_names')::text[]) AND enabled;

-- name: DeleteMissingCronJobs :exec
DELETE FROM cron_jobs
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

-- name: ClaimDispatchableScheduledRuns :many
-- Pending runs that have no River job yet and whose pipeline dependencies have
-- reached a terminal status. Must run inside the transaction that inserts the
-- River job, so a run is never bound to two jobs.
SELECT run.id, run.job_name, run.attempts, run.max_attempts
FROM scheduled_runs run
WHERE run.status = 'pending'
    AND run.river_job_id IS NULL
    AND run.available_at <= NOW()
    AND NOT EXISTS (
        SELECT 1
        FROM scheduled_runs dependency
        WHERE dependency.analysis_run_id = run.analysis_run_id
            AND dependency.job_name = ANY(run.depends_on)
            AND dependency.status IN ('pending', 'running')
    )
ORDER BY run.available_at, run.id
LIMIT sqlc.arg('limit_count')
FOR UPDATE OF run SKIP LOCKED;

-- name: BindScheduledRunToRiverJob :exec
UPDATE scheduled_runs
SET river_job_id = sqlc.arg('river_job_id')::bigint
WHERE id = sqlc.arg('id');

-- name: StartScheduledRun :one
UPDATE scheduled_runs
SET status = 'running',
    attempts = LEAST(attempts + 1, max_attempts),
    lease_owner = sqlc.arg('worker_id'),
    heartbeat_at = NOW(),
    started_at = COALESCE(started_at, NOW()),
    last_error = NULL
WHERE id = sqlc.arg('id')
    AND river_job_id = sqlc.arg('river_job_id')::bigint
    AND status IN ('pending', 'running')
RETURNING id, job_name, scheduled_at, attempts, max_attempts,
    COALESCE(analysis_run_id, 0)::bigint AS analysis_run_id;

-- name: HeartbeatScheduledRun :execrows
UPDATE scheduled_runs
SET heartbeat_at = NOW()
WHERE id = sqlc.arg('id')
    AND river_job_id = sqlc.arg('river_job_id')::bigint
    AND status = 'running';

-- name: FinishScheduledRun :execrows
UPDATE scheduled_runs
SET status = sqlc.arg('status'),
    lease_owner = NULL,
    heartbeat_at = NOW(),
    last_error = NULLIF(sqlc.arg('last_error')::text, ''),
    input_fingerprint = COALESCE(sqlc.narg('input_fingerprint'), input_fingerprint),
    finished_at = NOW()
WHERE id = sqlc.arg('id')
    AND river_job_id = sqlc.arg('river_job_id')::bigint
    AND status = 'running';

-- name: RetryScheduledRunLater :execrows
-- The attempt failed and River will retry the same job at available_at.
UPDATE scheduled_runs
SET status = 'pending',
    lease_owner = NULL,
    heartbeat_at = NOW(),
    available_at = sqlc.arg('available_at'),
    last_error = NULLIF(sqlc.arg('last_error')::text, '')
WHERE id = sqlc.arg('id')
    AND river_job_id = sqlc.arg('river_job_id')::bigint
    AND status = 'running';

-- name: DeferScheduledRun :execrows
-- The attempt did not run (lock held, shutdown, upstream asked to wait), so it
-- does not count against max_attempts.
UPDATE scheduled_runs
SET status = 'pending',
    attempts = GREATEST(attempts - 1, 0),
    lease_owner = NULL,
    heartbeat_at = NOW(),
    available_at = NOW() + make_interval(secs => sqlc.arg('delay_seconds')::int),
    last_error = NULL
WHERE id = sqlc.arg('id')
    AND river_job_id = sqlc.arg('river_job_id')::bigint
    AND status = 'running';

-- name: RecoverOrphanedScheduledRuns :many
-- Running rows whose worker stopped heartbeating. They are unbound from their
-- River job so the dispatcher can hand them to a fresh one.
WITH orphaned AS (
    SELECT id, river_job_id
    FROM scheduled_runs
    WHERE status = 'running'
        AND heartbeat_at < NOW() - make_interval(secs => sqlc.arg('stale_seconds')::int)
    FOR UPDATE SKIP LOCKED
)
UPDATE scheduled_runs run
SET status = CASE WHEN run.attempts >= run.max_attempts THEN 'failed' ELSE 'pending' END,
    river_job_id = NULL,
    lease_owner = NULL,
    available_at = NOW(),
    last_error = 'worker stopped while the run was in progress',
    finished_at = CASE WHEN run.attempts >= run.max_attempts THEN NOW() ELSE NULL END
FROM orphaned
WHERE run.id = orphaned.id
RETURNING run.id, run.job_name, run.status,
    COALESCE(orphaned.river_job_id, 0)::bigint AS river_job_id,
    COALESCE(run.analysis_run_id, 0)::bigint AS analysis_run_id;

-- name: ListStalePendingBoundScheduledRuns :many
-- Runs waiting on a River retry well past their retry time. The caller checks
-- whether the River job still exists.
SELECT id, job_name, river_job_id::bigint AS river_job_id
FROM scheduled_runs
WHERE status = 'pending'
    AND river_job_id IS NOT NULL
    AND available_at < NOW() - make_interval(secs => sqlc.arg('stale_seconds')::int)
ORDER BY id
LIMIT sqlc.arg('limit_count');

-- name: UnbindScheduledRun :execrows
UPDATE scheduled_runs
SET river_job_id = NULL, available_at = NOW()
WHERE id = sqlc.arg('id')
    AND river_job_id = sqlc.arg('river_job_id')::bigint
    AND status = 'pending';

-- name: GetLastScheduledRunFingerprint :one
SELECT COALESCE(input_fingerprint, '')::text AS input_fingerprint
FROM scheduled_runs
WHERE job_name = sqlc.arg('job_name')
    AND status IN ('completed', 'skipped')
    AND input_fingerprint IS NOT NULL
ORDER BY scheduled_at DESC
LIMIT 1;

-- name: CreateAnalysisRun :one
INSERT INTO analysis_runs (scheduled_at)
VALUES (sqlc.arg('scheduled_at'))
ON CONFLICT (scheduled_at) DO NOTHING
RETURNING id;

-- name: EnqueueAnalysisStep :exec
INSERT INTO scheduled_runs (
    job_name, scheduled_at, available_at, max_attempts, analysis_run_id, depends_on
)
VALUES (
    sqlc.arg('job_name'), sqlc.arg('scheduled_at'), NOW(), sqlc.arg('max_attempts'),
    sqlc.arg('analysis_run_id')::bigint, sqlc.arg('depends_on')::text[]
)
ON CONFLICT (job_name, scheduled_at) DO NOTHING;

-- name: FinishAnalysisRunIfDone :one
UPDATE analysis_runs run
SET status = CASE
        WHEN EXISTS (
            SELECT 1 FROM scheduled_runs step
            WHERE step.analysis_run_id = run.id AND step.status = 'failed'
        ) THEN 'partial'
        ELSE 'completed'
    END,
    finished_at = NOW()
WHERE run.id = sqlc.arg('id')
    AND run.status = 'running'
    AND NOT EXISTS (
        SELECT 1 FROM scheduled_runs step
        WHERE step.analysis_run_id = run.id AND step.status IN ('pending', 'running')
    )
RETURNING run.id, run.status, run.scheduled_at, run.created_at, run.finished_at;

-- name: ListOpenAnalysisRunIDs :many
SELECT id FROM analysis_runs WHERE status = 'running' ORDER BY id;

-- name: ListAnalysisRunSteps :many
SELECT job_name, status, started_at, finished_at, COALESCE(last_error, '')::text AS last_error
FROM scheduled_runs
WHERE analysis_run_id = sqlc.arg('analysis_run_id')::bigint
ORDER BY started_at NULLS LAST, id;

-- name: GetOverdueAnalysisRun :one
SELECT id, scheduled_at, created_at
FROM analysis_runs
WHERE status = 'running'
    AND created_at < NOW() - make_interval(secs => sqlc.arg('overdue_seconds')::int)
ORDER BY created_at
LIMIT 1;

-- name: BumpIngestionGeneration :exec
UPDATE ingestion_generation
SET generation = generation + 1, updated_at = NOW()
WHERE singleton;

-- name: GetAnalysisInputState :one
SELECT
    (SELECT generation FROM ingestion_generation WHERE singleton)::bigint AS generation,
    COALESCE((
        SELECT md5(string_agg(key || '=' || value, ';' ORDER BY key))
        FROM service_config
    ), '')::text AS config_hash;

-- name: CountFreshOperationalProcessHeartbeats :one
SELECT COUNT(*)::int AS total,
    COUNT(*) FILTER (
        WHERE heartbeat_at >= NOW() - make_interval(secs => sqlc.arg('max_age_seconds')::int)
    )::int AS fresh
FROM operational_process_heartbeats
WHERE process_name = ANY(sqlc.arg('process_names')::text[]);

-- name: GetLastCompletedScheduledRunID :one
SELECT COALESCE(MAX(id), 0)::bigint AS id
FROM scheduled_runs
WHERE job_name = ANY(sqlc.arg('job_names')::text[]) AND status = 'completed';
