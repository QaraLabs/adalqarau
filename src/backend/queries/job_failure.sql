-- name: RecordJobFailure :one
INSERT INTO job_failures (job_name, job_id, error_message, failure_count, first_failure_at, last_failure_at, created_at, updated_at)
VALUES ($1, $2, $3, 1, $4, $4, $4, $4)
ON CONFLICT (job_name) DO UPDATE SET
    job_id = EXCLUDED.job_id,
    error_message = CASE
        WHEN job_failures.error_message = EXCLUDED.error_message THEN job_failures.error_message
        ELSE EXCLUDED.error_message
    END,
    failure_count = job_failures.failure_count + 1,
    last_failure_at = EXCLUDED.last_failure_at,
    updated_at = EXCLUDED.updated_at
RETURNING id, job_name, job_id, error_message, failure_count, first_failure_at, last_failure_at, dead_lettered, dead_lettered_at, reset_at, created_at, updated_at;

-- name: MarkJobDeadLettered :exec
UPDATE job_failures
SET dead_lettered = true, dead_lettered_at = $2, updated_at = $2
WHERE job_name = $1;

-- name: GetJobFailureRecord :one
SELECT id, job_name, job_id, error_message, failure_count, first_failure_at, last_failure_at, dead_lettered, dead_lettered_at, reset_at, created_at, updated_at
FROM job_failures
WHERE job_name = $1;

-- name: IsJobDeadLettered :one
SELECT dead_lettered FROM job_failures WHERE job_name = $1;

-- name: ResetJobFailure :exec
UPDATE job_failures
SET failure_count = 0, dead_lettered = false, dead_lettered_at = NULL, reset_at = $2, updated_at = $2
WHERE job_name = $1;

-- name: ListDeadLetteredJobs :many
SELECT id, job_name, job_id, error_message, failure_count, first_failure_at, last_failure_at, dead_lettered, dead_lettered_at, reset_at, created_at, updated_at
FROM job_failures
WHERE dead_lettered = true
ORDER BY dead_lettered_at DESC;

-- name: ListJobFailures :many
SELECT id, job_name, job_id, error_message, failure_count, first_failure_at, last_failure_at, dead_lettered, dead_lettered_at, reset_at, created_at, updated_at
FROM job_failures
WHERE failure_count > 0
ORDER BY last_failure_at DESC;

-- name: CleanupOldJobFailureRecords :execrows
DELETE FROM job_failures WHERE reset_at IS NOT NULL AND reset_at < $1;
