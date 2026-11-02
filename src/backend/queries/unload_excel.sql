-- name: CreateUnloadRequest :one
INSERT INTO unload_requests (
	request, status, url, author, created_at, updated_at, indicator,
	owner_user_id, created_notification_sent_at
)
VALUES (
	sqlc.arg('request')::text::jsonb, sqlc.arg('status'), sqlc.arg('url'),
	sqlc.arg('author'), NOW(), NOW(), sqlc.arg('indicator'),
	sqlc.arg('owner_user_id'), NULL
)
RETURNING id::bigint;

-- name: NotifyUnloadCreated :exec
SELECT pg_notify(sqlc.arg('channel'), sqlc.arg('payload'));

-- name: ListUnloadRequests :many
SELECT id::bigint AS id, request, status, url, author, created_at, updated_at, indicator,
  output_bucket, output_key, output_expires_at
FROM unload_requests
WHERE sqlc.arg('admin_override')::boolean
  AND (
    sqlc.arg('all_regions')::boolean
    OR (
      jsonb_typeof(request->'regions') = 'array'
      AND jsonb_array_length(request->'regions') > 0
      AND NOT EXISTS (
        SELECT 1
        FROM jsonb_array_elements_text(request->'regions') AS requested_region(value)
        WHERE requested_region.value::integer <> ALL(sqlc.arg('region_ids')::integer[])
      )
    )
  )
ORDER BY updated_at DESC;

-- name: ListUnloadRequestsByAuthor :many
SELECT id::bigint AS id, request, status, url, author, created_at, updated_at, indicator,
  output_bucket, output_key, output_expires_at
FROM unload_requests
WHERE (
    (
      (NOT sqlc.arg('admin_override')::boolean OR sqlc.arg('target_login') = sqlc.arg('context_login'))
      AND (
        owner_user_id = sqlc.arg('user_id')
        OR (owner_user_id IS NULL AND author = sqlc.arg('context_login'))
      )
    )
    OR (
      sqlc.arg('admin_override')::boolean
      AND author = sqlc.arg('target_login')
      AND (
        sqlc.arg('all_regions')::boolean
        OR (
          jsonb_typeof(request->'regions') = 'array'
          AND jsonb_array_length(request->'regions') > 0
          AND NOT EXISTS (
            SELECT 1
            FROM jsonb_array_elements_text(request->'regions') AS requested_region(value)
            WHERE requested_region.value::integer <> ALL(sqlc.arg('region_ids')::integer[])
          )
        )
      )
    )
  )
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
        failure_notification_due_at = NOW(),
        failure_notification_attempts = 0,
        failure_notification_retry_not_before = NULL,
        failure_notification_last_error = NULL,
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
      AND ur0.staging_key IS NULL
      AND ur0.publication_key IS NULL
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
    failure_notification_due_at = NULL,
    updated_at = NOW()
FROM next_request
WHERE ur.id = next_request.id
RETURNING ur.id::bigint AS id, ur.request, ur.status, ur.url, ur.author, ur.created_at, ur.updated_at, ur.indicator,
			ur.lease_token;

-- name: GetUnloadDownloadObject :one
SELECT output_bucket, output_key, output_expires_at
FROM unload_requests
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_completed')
  AND output_bucket IS NOT NULL
  AND output_key IS NOT NULL
  AND output_expires_at > NOW()
  AND (
    owner_user_id = sqlc.arg('user_id')
    OR (owner_user_id IS NULL AND author = sqlc.arg('context_login'))
    OR (
      sqlc.arg('admin_override')::boolean
      AND (
        sqlc.arg('all_regions')::boolean
        OR (
          jsonb_typeof(request->'regions') = 'array'
          AND jsonb_array_length(request->'regions') > 0
          AND NOT EXISTS (
            SELECT 1
            FROM jsonb_array_elements_text(request->'regions') AS requested_region(value)
            WHERE requested_region.value::integer <> ALL(sqlc.arg('region_ids')::integer[])
          )
        )
      )
    )
  );

-- name: UpdateUnloadStatus :one
UPDATE unload_requests
SET status = sqlc.arg('status'),
    locked_at = NULL,
    locked_by = NULL,
    lease_token = NULL,
    retry_not_before = NULL,
    updated_at = NOW()
WHERE id = sqlc.arg('id')
  AND status IN (sqlc.arg('status_created'), sqlc.arg('status_in_progress'))
  AND (
    owner_user_id = sqlc.arg('user_id')
    OR (owner_user_id IS NULL AND author = sqlc.arg('context_login'))
    OR (
      sqlc.arg('admin_override')::boolean
      AND (
        sqlc.arg('all_regions')::boolean
        OR (
          jsonb_typeof(request->'regions') = 'array'
          AND jsonb_array_length(request->'regions') > 0
          AND NOT EXISTS (
            SELECT 1
            FROM jsonb_array_elements_text(request->'regions') AS requested_region(value)
            WHERE requested_region.value::integer <> ALL(sqlc.arg('region_ids')::integer[])
          )
        )
      )
    )
  )
RETURNING id::bigint;

-- name: RecordUnloadStagingObject :one
UPDATE unload_requests
SET staging_bucket = sqlc.arg('bucket')::text,
    staging_key = sqlc.arg('key')::text,
    staging_worker_id = sqlc.arg('worker_id')::text,
    staging_lease_token = sqlc.arg('lease_token')::text,
    staging_created_at = NOW(),
    staging_cleanup_retry_not_before = NULL,
    staging_cleanup_last_error = NULL
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_in_progress')
  AND locked_by = sqlc.arg('worker_id')::text
  AND lease_token = sqlc.arg('lease_token')::text
  AND staging_key IS NULL
RETURNING id::bigint;

-- name: ClearUnloadStagingObject :one
UPDATE unload_requests
SET staging_bucket = NULL,
    staging_key = NULL,
    staging_worker_id = NULL,
    staging_lease_token = NULL,
    staging_created_at = NULL,
    staging_cleanup_retry_not_before = NULL,
    staging_cleanup_locked_by = NULL,
    staging_cleanup_lease_token = NULL,
    staging_cleanup_lease_expires_at = NULL,
    staging_cleanup_last_error = NULL
WHERE id = sqlc.arg('id')
  AND staging_key = sqlc.arg('key')::text
  AND staging_worker_id = sqlc.arg('worker_id')::text
  AND staging_lease_token = sqlc.arg('lease_token')::text
RETURNING id::bigint;

-- name: ClaimNextUnloadStagingCleanup :one
WITH candidate AS (
  SELECT ur0.id
  FROM unload_requests ur0
  WHERE ur0.staging_key IS NOT NULL
    AND ur0.staging_created_at <= NOW() - make_interval(secs => sqlc.arg('stale_after_seconds')::int)
    AND (ur0.staging_cleanup_retry_not_before IS NULL OR ur0.staging_cleanup_retry_not_before <= NOW())
    AND (
      ur0.staging_cleanup_lease_token IS NULL
      OR ur0.staging_cleanup_lease_expires_at IS NULL
      OR ur0.staging_cleanup_lease_expires_at <= NOW()
    )
    AND NOT (
      ur0.status = sqlc.arg('status_in_progress')
      AND ur0.locked_by = ur0.staging_worker_id
      AND ur0.lease_token = ur0.staging_lease_token
      AND ur0.locked_at > NOW() - make_interval(secs => sqlc.arg('stale_after_seconds')::int)
    )
  ORDER BY ur0.staging_created_at, ur0.id
  FOR UPDATE SKIP LOCKED
  LIMIT 1
)
UPDATE unload_requests ur
SET staging_cleanup_attempts = ur.staging_cleanup_attempts + 1,
    staging_cleanup_locked_by = sqlc.arg('worker_id')::text,
    staging_cleanup_lease_token = sqlc.arg('cleanup_token')::text,
    staging_cleanup_lease_expires_at = NOW() + make_interval(secs => sqlc.arg('cleanup_lease_seconds')::int),
    staging_cleanup_retry_not_before = NULL,
    staging_cleanup_last_error = NULL
FROM candidate
WHERE ur.id = candidate.id
RETURNING ur.id::bigint AS id, ur.staging_bucket, ur.staging_key, ur.staging_cleanup_lease_token;

-- name: CompleteUnloadStagingCleanup :one
UPDATE unload_requests
SET staging_bucket = NULL,
    staging_key = NULL,
    staging_worker_id = NULL,
    staging_lease_token = NULL,
    staging_created_at = NULL,
    staging_cleanup_retry_not_before = NULL,
    staging_cleanup_locked_by = NULL,
    staging_cleanup_lease_token = NULL,
    staging_cleanup_lease_expires_at = NULL,
    staging_cleanup_last_error = NULL
WHERE id = sqlc.arg('id')
  AND staging_cleanup_locked_by = sqlc.arg('worker_id')::text
  AND staging_cleanup_lease_token = sqlc.arg('cleanup_token')::text
RETURNING id::bigint;

-- name: FailUnloadStagingCleanup :one
UPDATE unload_requests
SET staging_cleanup_retry_not_before = NOW() + make_interval(secs => sqlc.arg('retry_delay_seconds')::int),
    staging_cleanup_locked_by = NULL,
    staging_cleanup_lease_token = NULL,
    staging_cleanup_lease_expires_at = NULL,
    staging_cleanup_last_error = sqlc.arg('last_error')::text
WHERE id = sqlc.arg('id')
  AND staging_cleanup_locked_by = sqlc.arg('worker_id')::text
  AND staging_cleanup_lease_token = sqlc.arg('cleanup_token')::text
RETURNING staging_cleanup_attempts;

-- name: RecordUnloadPublicationObject :one
UPDATE unload_requests
SET publication_bucket = sqlc.arg('bucket')::text,
    publication_key = sqlc.arg('key')::text,
    publication_token = sqlc.arg('publication_token')::text,
    publication_worker_id = sqlc.arg('worker_id')::text,
    publication_lease_token = sqlc.arg('lease_token')::text,
    publication_created_at = NOW(),
    publication_cleanup_retry_not_before = NULL,
    publication_cleanup_last_error = NULL
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_in_progress')
  AND locked_by = sqlc.arg('worker_id')::text
  AND lease_token = sqlc.arg('lease_token')::text
  AND publication_key IS NULL
RETURNING id::bigint;

-- name: ClearUnloadPublicationObject :one
UPDATE unload_requests
SET publication_bucket = NULL,
    publication_key = NULL,
    publication_token = NULL,
    publication_worker_id = NULL,
    publication_lease_token = NULL,
    publication_created_at = NULL,
    publication_cleanup_retry_not_before = NULL,
    publication_cleanup_locked_by = NULL,
    publication_cleanup_lease_token = NULL,
    publication_cleanup_lease_expires_at = NULL,
    publication_cleanup_last_error = NULL
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_completed')
  AND publication_key = sqlc.arg('key')::text
  AND publication_token = sqlc.arg('publication_token')::text
  AND publication_worker_id = sqlc.arg('worker_id')::text
  AND publication_lease_token = sqlc.arg('lease_token')::text
RETURNING id::bigint;

-- name: ClaimNextUnloadPublicationCleanup :one
WITH candidate AS (
  SELECT ur0.id
  FROM unload_requests ur0
  WHERE ur0.publication_key IS NOT NULL
    AND (ur0.publication_cleanup_retry_not_before IS NULL OR ur0.publication_cleanup_retry_not_before <= NOW())
    AND (
      ur0.publication_cleanup_lease_token IS NULL
      OR ur0.publication_cleanup_lease_expires_at IS NULL
      OR ur0.publication_cleanup_lease_expires_at <= NOW()
    )
    AND (
      ur0.status = sqlc.arg('status_completed')
      OR NOT (
        ur0.status = sqlc.arg('status_in_progress')
        AND ur0.locked_by = ur0.publication_worker_id
        AND ur0.lease_token = ur0.publication_lease_token
        AND ur0.locked_at > NOW() - make_interval(secs => sqlc.arg('active_lease_seconds')::int)
      )
    )
  ORDER BY ur0.publication_created_at, ur0.id
  FOR UPDATE SKIP LOCKED
  LIMIT 1
)
UPDATE unload_requests ur
SET publication_cleanup_attempts = ur.publication_cleanup_attempts + 1,
    publication_cleanup_locked_by = sqlc.arg('worker_id')::text,
    publication_cleanup_lease_token = sqlc.arg('cleanup_token')::text,
    publication_cleanup_lease_expires_at = NOW() + make_interval(secs => sqlc.arg('cleanup_lease_seconds')::int),
    publication_cleanup_retry_not_before = NULL,
    publication_cleanup_last_error = NULL
FROM candidate
WHERE ur.id = candidate.id
RETURNING ur.id::bigint AS id, ur.status, ur.publication_bucket, ur.publication_key,
    ur.publication_token, ur.publication_cleanup_lease_token, ur.publication_cleanup_attempts;

-- name: CompleteUnloadPublicationCleanup :one
UPDATE unload_requests
SET publication_bucket = NULL,
    publication_key = NULL,
    publication_token = NULL,
    publication_worker_id = NULL,
    publication_lease_token = NULL,
    publication_created_at = NULL,
    publication_cleanup_retry_not_before = NULL,
    publication_cleanup_locked_by = NULL,
    publication_cleanup_lease_token = NULL,
    publication_cleanup_lease_expires_at = NULL,
    publication_cleanup_last_error = NULL
WHERE id = sqlc.arg('id')
  AND publication_cleanup_locked_by = sqlc.arg('worker_id')::text
  AND publication_cleanup_lease_token = sqlc.arg('cleanup_token')::text
RETURNING id::bigint;

-- name: FailUnloadPublicationCleanup :one
UPDATE unload_requests
SET publication_cleanup_retry_not_before = NOW() + make_interval(secs => sqlc.arg('retry_delay_seconds')::int),
    publication_cleanup_locked_by = NULL,
    publication_cleanup_lease_token = NULL,
    publication_cleanup_lease_expires_at = NULL,
    publication_cleanup_last_error = sqlc.arg('last_error')::text
WHERE id = sqlc.arg('id')
  AND publication_cleanup_locked_by = sqlc.arg('worker_id')::text
  AND publication_cleanup_lease_token = sqlc.arg('cleanup_token')::text
RETURNING publication_cleanup_attempts, publication_cleanup_retry_not_before;

-- name: CheckUnloadLease :one
SELECT id::bigint
FROM unload_requests
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_in_progress')
  AND locked_by = sqlc.arg('worker_id')::text
  AND lease_token = sqlc.arg('lease_token')::text
  AND locked_at IS NOT NULL
  AND locked_at > NOW() - make_interval(secs => sqlc.arg('lease_duration_seconds')::int);

-- name: CompleteUnload :one
UPDATE unload_requests
SET status = sqlc.arg('status'),
    url = '',
    output_bucket = sqlc.arg('bucket')::text,
    output_key = sqlc.arg('key')::text,
    output_expires_at = NOW() + INTERVAL '24 hours',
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
  AND locked_at IS NOT NULL
  AND locked_at > NOW() - make_interval(secs => sqlc.arg('lease_duration_seconds')::int)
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
        WHEN attempts >= sqlc.arg('max_attempts')::int THEN sqlc.arg('status_failed')::int
        ELSE sqlc.arg('status_created')::int
    END,
    last_error = sqlc.arg('last_error')::text,
    retry_not_before = CASE
        WHEN attempts >= sqlc.arg('max_attempts')::int THEN NULL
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
        failure_notification_due_at = NOW(),
        failure_notification_attempts = 0,
        failure_notification_retry_not_before = NULL,
        failure_notification_last_error = NULL,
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
    failure_notification_due_at = NULL,
    updated_at = NOW()
WHERE ur.id = sqlc.arg('id')
  AND ur.attempts < sqlc.arg('max_attempts')
  AND ur.staging_key IS NULL
  AND ur.publication_key IS NULL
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
		ur.lease_token;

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

-- name: ClaimNextUnloadFailureNotification :one
WITH next_notification AS (
	SELECT ur0.id
	FROM unload_requests ur0
	WHERE ur0.failure_notification_due_at IS NOT NULL
		AND ur0.status = sqlc.arg('status_failed')
		AND ur0.failure_notification_attempts < sqlc.arg('max_attempts')
		AND (
			ur0.failure_notification_retry_not_before IS NULL
			OR ur0.failure_notification_retry_not_before <= NOW()
		)
		AND (
			ur0.failure_notification_lease_token IS NULL
			OR ur0.failure_notification_lease_expires_at IS NULL
			OR ur0.failure_notification_lease_expires_at <= NOW()
		)
	ORDER BY ur0.failure_notification_due_at, ur0.id
	FOR UPDATE SKIP LOCKED
	LIMIT 1
)
UPDATE unload_requests
SET failure_notification_attempts = unload_requests.failure_notification_attempts + 1,
	failure_notification_retry_not_before = NULL,
	failure_notification_lease_token = sqlc.arg('lease_token')::text,
	failure_notification_lease_expires_at = NOW() + make_interval(secs => sqlc.arg('lease_duration_seconds')::int),
	failure_notification_locked_by = sqlc.arg('worker_id')::text,
	failure_notification_last_error = NULL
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
	unload_requests.indicator;

-- name: CompleteUnloadFailureNotification :one
UPDATE unload_requests
SET failure_notification_due_at = NULL,
	failure_notification_retry_not_before = NULL,
	failure_notification_lease_token = NULL,
	failure_notification_lease_expires_at = NULL,
	failure_notification_locked_by = NULL,
	failure_notification_last_error = NULL
WHERE id = sqlc.arg('id')
	AND failure_notification_due_at IS NOT NULL
	AND failure_notification_locked_by = sqlc.arg('worker_id')::text
	AND failure_notification_lease_token = sqlc.arg('lease_token')::text
RETURNING id::bigint;

-- name: FailUnloadFailureNotification :one
UPDATE unload_requests
SET failure_notification_retry_not_before = NOW() + make_interval(secs => sqlc.arg('retry_delay_seconds')::int),
	failure_notification_lease_token = NULL,
	failure_notification_lease_expires_at = NULL,
	failure_notification_locked_by = NULL,
	failure_notification_last_error = sqlc.arg('last_error')::text
WHERE id = sqlc.arg('id')
	AND failure_notification_due_at IS NOT NULL
	AND failure_notification_locked_by = sqlc.arg('worker_id')::text
	AND failure_notification_lease_token = sqlc.arg('lease_token')::text
RETURNING failure_notification_attempts;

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
