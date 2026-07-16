-- name: CreateUnloadRequest :one
INSERT INTO unload_requests (
	request, status, url, author, created_at, updated_at, indicator,
	e2e_actor_id, e2e_run_id, created_notification_sent_at
)
VALUES (
	sqlc.arg('request')::text::jsonb, sqlc.arg('status'), sqlc.arg('url'),
	sqlc.arg('author'), NOW(), NOW(), sqlc.arg('indicator'),
	sqlc.narg('e2e_actor_id'), sqlc.narg('e2e_run_id'), NULL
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

-- name: IsUnloadCreationNotificationQueueIndexReady :one
SELECT EXISTS (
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
      AND index_class.relname = 'idx_unload_requests_creation_notification_queue'
      AND index_class.relkind = 'i'
      AND table_namespace.nspname = 'public'
      AND table_class.relname = 'unload_requests'
      AND access_method.amname = 'btree'
      AND index_catalog.indisvalid
      AND index_catalog.indisready
      AND NOT index_catalog.indisunique
      AND index_catalog.indnkeyatts = 2
      AND index_catalog.indnatts = 2
      AND index_catalog.indexprs IS NULL
      AND index_catalog.indpred IS NOT NULL
      AND pg_get_indexdef(index_catalog.indexrelid, 1, FALSE) = 'created_at'
      AND pg_get_indexdef(index_catalog.indexrelid, 2, FALSE) = 'id'
      AND LOWER(REGEXP_REPLACE(
          pg_get_expr(index_catalog.indpred, index_catalog.indrelid),
          '[[:space:]()]',
          '',
          'g'
      )) = 'created_notification_sent_atisnull'
)::boolean AS ready;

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

-- name: ClaimNextUnloadCreationNotification :one
WITH next_notification AS (
	SELECT ur0.id
	FROM unload_requests ur0
	WHERE ur0.created_notification_sent_at IS NULL
		AND (
			ur0.created_notification_retry_not_before IS NULL
			OR ur0.created_notification_retry_not_before <= NOW()
		)
		AND (
			ur0.created_notification_lease_token IS NULL
			OR ur0.created_notification_lease_expires_at IS NULL
			OR ur0.created_notification_lease_expires_at <= NOW()
		)
	ORDER BY ur0.created_at, ur0.id
	FOR UPDATE SKIP LOCKED
	LIMIT 1
)
UPDATE unload_requests
SET created_notification_attempts = unload_requests.created_notification_attempts + 1,
	created_notification_retry_not_before = NULL,
	created_notification_lease_token = sqlc.arg('lease_token')::text,
	created_notification_lease_expires_at = NOW() + make_interval(secs => sqlc.arg('lease_duration_seconds')::int),
	created_notification_locked_by = sqlc.arg('worker_id')::text,
	created_notification_last_error = NULL
FROM next_notification
WHERE unload_requests.id = next_notification.id
RETURNING
	unload_requests.id::bigint AS id,
	unload_requests.request,
	unload_requests.status,
	unload_requests.url,
	unload_requests.author,
	unload_requests.created_at,
	unload_requests.updated_at,
	unload_requests.indicator,
	unload_requests.e2e_actor_id,
	unload_requests.e2e_run_id,
	unload_requests.created_notification_lease_token;

-- name: CompleteUnloadCreationNotification :one
UPDATE unload_requests
SET created_notification_sent_at = NOW(),
	created_notification_retry_not_before = NULL,
	created_notification_lease_token = NULL,
	created_notification_lease_expires_at = NULL,
	created_notification_locked_by = NULL,
	created_notification_last_error = NULL
WHERE id = sqlc.arg('id')
	AND created_notification_sent_at IS NULL
	AND created_notification_locked_by = sqlc.arg('worker_id')::text
	AND created_notification_lease_token = sqlc.arg('lease_token')::text
RETURNING created_notification_sent_at;

-- name: FailUnloadCreationNotification :one
UPDATE unload_requests
SET created_notification_retry_not_before = NOW() + make_interval(secs => sqlc.arg('retry_delay_seconds')::int),
	created_notification_lease_token = NULL,
	created_notification_lease_expires_at = NULL,
	created_notification_locked_by = NULL,
	created_notification_last_error = sqlc.arg('last_error')::text
WHERE id = sqlc.arg('id')
	AND created_notification_sent_at IS NULL
	AND created_notification_locked_by = sqlc.arg('worker_id')::text
	AND created_notification_lease_token = sqlc.arg('lease_token')::text
RETURNING created_notification_attempts;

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
