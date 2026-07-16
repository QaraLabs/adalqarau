-- name: CreateUnloadRequest :one
INSERT INTO unload_requests (
	request, status, url, author, created_at, updated_at, indicator,
	e2e_actor_id, e2e_run_id
)
VALUES (
	sqlc.arg('request')::text::jsonb, sqlc.arg('status'), sqlc.arg('url'),
	sqlc.arg('author'), NOW(), NOW(), sqlc.arg('indicator'),
	sqlc.narg('e2e_actor_id'), sqlc.narg('e2e_run_id')
)
RETURNING id::bigint;

-- name: NotifyUnloadCreated :exec
SELECT pg_notify(sqlc.arg('channel'), sqlc.arg('payload'));

-- name: ListUnloadRequests :many
SELECT id::bigint AS id, request, status, url, author, created_at, updated_at, indicator,
	e2e_actor_id, e2e_run_id
FROM unload_requests
ORDER BY updated_at DESC;

-- name: ListUnloadRequestsByAuthor :many
SELECT id::bigint AS id, request, status, url, author, created_at, updated_at, indicator,
	e2e_actor_id, e2e_run_id
FROM unload_requests
WHERE author = sqlc.arg('author')
ORDER BY id DESC;

-- name: ClaimNextUnloadRequest :one
WITH expired_exhausted AS (
    SELECT ur0.id
    FROM unload_requests ur0
    WHERE ur0.status = sqlc.arg('status_in_progress')
      AND (ur0.locked_at IS NULL OR ur0.locked_at <= NOW() - make_interval(secs => sqlc.arg('lease_duration_seconds')::int))
      AND ur0.attempts >= sqlc.arg('max_attempts')
    ORDER BY ur0.created_at
    LIMIT sqlc.arg('dead_letter_batch_size')
    FOR UPDATE SKIP LOCKED
), dead_lettered AS (
    UPDATE unload_requests ur
    SET status = sqlc.arg('status_failed'),
        last_error = sqlc.arg('lease_expired_error')::text,
        locked_at = NULL,
        locked_by = NULL,
        lease_token = NULL,
        retry_not_before = NULL,
        updated_at = NOW()
    FROM expired_exhausted
    WHERE ur.id = expired_exhausted.id
), next_request AS (
    SELECT ur0.id
    FROM unload_requests ur0
    WHERE (
        (
            ur0.status = sqlc.arg('status_created')
            AND (ur0.retry_not_before IS NULL OR ur0.retry_not_before <= NOW())
        )
        OR (
            ur0.status = sqlc.arg('status_in_progress')
            AND (ur0.locked_at IS NULL OR ur0.locked_at <= NOW() - make_interval(secs => sqlc.arg('lease_duration_seconds')::int))
        )
    )
      AND ur0.attempts < sqlc.arg('max_attempts')
    ORDER BY ur0.created_at
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
UPDATE unload_requests ur
SET status = sqlc.arg('status_in_progress'),
    attempts = ur.attempts + 1,
    last_error = NULL,
    retry_not_before = NULL,
    locked_at = NOW(),
    locked_by = sqlc.arg('worker_id')::text,
    lease_token = sqlc.arg('lease_token')::text,
    updated_at = NOW()
FROM next_request
WHERE ur.id = next_request.id
RETURNING ur.id::bigint AS id, ur.request, ur.status, ur.url, ur.author, ur.created_at, ur.updated_at, ur.indicator,
		  ur.e2e_actor_id, ur.e2e_run_id, ur.lease_token;

-- name: GetUnloadDownloadURL :one
SELECT url
FROM unload_requests
WHERE id = sqlc.arg('id');

-- name: UpdateUnloadStatus :exec
UPDATE unload_requests
SET status = sqlc.arg('status'),
    locked_at = NULL,
    locked_by = NULL,
    lease_token = NULL,
    retry_not_before = NULL,
    updated_at = NOW()
WHERE id = sqlc.arg('id');

-- name: CompleteUnload :one
UPDATE unload_requests
SET status = sqlc.arg('status'),
    url = sqlc.arg('url'),
    last_error = NULL,
    locked_at = NULL,
    locked_by = NULL,
    lease_token = NULL,
    retry_not_before = NULL,
    updated_at = NOW()
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_in_progress')
  AND locked_by = sqlc.arg('worker_id')::text
  AND lease_token = sqlc.arg('lease_token')::text
RETURNING status;

-- name: FailUnload :one
UPDATE unload_requests
SET status = CASE
        WHEN attempts >= sqlc.arg('max_attempts') THEN sqlc.arg('status_failed')
        ELSE sqlc.arg('status_created')
    END,
    last_error = sqlc.arg('last_error')::text,
    retry_not_before = CASE
        WHEN attempts >= sqlc.arg('max_attempts') THEN NULL
        ELSE NOW() + make_interval(secs => sqlc.arg('retry_delay_seconds')::int)
    END,
    locked_at = NULL,
    locked_by = NULL,
    lease_token = NULL,
    updated_at = NOW()
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_in_progress')
  AND locked_by = sqlc.arg('worker_id')::text
  AND lease_token = sqlc.arg('lease_token')::text
RETURNING status;

-- name: ClaimUnloadRequestByID :one
WITH expired_exhausted AS (
    SELECT id
    FROM unload_requests
    WHERE id = sqlc.arg('id')
      AND status = sqlc.arg('status_in_progress')
      AND (locked_at IS NULL OR locked_at <= NOW() - make_interval(secs => sqlc.arg('lease_duration_seconds')::int))
      AND attempts >= sqlc.arg('max_attempts')
    FOR UPDATE
), dead_lettered AS (
    UPDATE unload_requests ur
    SET status = sqlc.arg('status_failed'),
        last_error = sqlc.arg('lease_expired_error')::text,
        locked_at = NULL,
        locked_by = NULL,
        lease_token = NULL,
        retry_not_before = NULL,
        updated_at = NOW()
    FROM expired_exhausted
    WHERE ur.id = expired_exhausted.id
    RETURNING ur.id
)
UPDATE unload_requests AS ur
SET status = sqlc.arg('status_in_progress'),
    attempts = ur.attempts + 1,
    last_error = NULL,
    retry_not_before = NULL,
    locked_at = NOW(),
    locked_by = sqlc.arg('worker_id')::text,
    lease_token = sqlc.arg('lease_token')::text,
    updated_at = NOW()
WHERE ur.id = sqlc.arg('id')
  AND ur.attempts < sqlc.arg('max_attempts')
  AND NOT EXISTS (SELECT 1 FROM dead_lettered)
  AND (
      (
          ur.status = sqlc.arg('status_created')
          AND (ur.retry_not_before IS NULL OR ur.retry_not_before <= NOW())
      )
      OR (
          ur.status = sqlc.arg('status_in_progress')
          AND (ur.locked_at IS NULL OR ur.locked_at <= NOW() - make_interval(secs => sqlc.arg('lease_duration_seconds')::int))
      )
  )
RETURNING ur.id::bigint AS id, ur.request, ur.status, ur.url, ur.author, ur.created_at, ur.updated_at, ur.indicator,
	ur.e2e_actor_id, ur.e2e_run_id, ur.lease_token;

-- name: RenewUnloadLease :one
UPDATE unload_requests
SET locked_at = NOW(), updated_at = NOW()
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_in_progress')
  AND locked_by = sqlc.arg('worker_id')::text
  AND lease_token = sqlc.arg('lease_token')::text
  AND locked_at IS NOT NULL
  AND locked_at > NOW() - make_interval(secs => sqlc.arg('lease_duration_seconds')::int)
RETURNING status;
