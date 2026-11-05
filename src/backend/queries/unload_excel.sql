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
    lease_token = NULL,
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

-- name: ClaimUnloadRequest :one
-- Starts one attempt of a request that is still waiting or whose previous
-- attempt never finished. The fresh lease token fences out every earlier
-- attempt; the objects an earlier attempt recorded are returned so this one can
-- remove them before it records its own.
UPDATE unload_requests
SET status = sqlc.arg('status_in_progress'),
    last_error = NULL,
    locked_at = NOW(),
    lease_token = sqlc.arg('lease_token')::text,
    updated_at = NOW()
WHERE id = sqlc.arg('id')
  AND status IN (sqlc.arg('status_created'), sqlc.arg('status_in_progress'))
RETURNING id::bigint AS id, request, status, url, author, created_at, updated_at, indicator,
    staging_bucket, staging_key, staging_lease_token,
    publication_bucket, publication_key, publication_token, publication_lease_token,
    publication_cleanup_attempts;

-- name: CheckUnloadLease :one
SELECT id::bigint
FROM unload_requests
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_in_progress')
  AND lease_token = sqlc.arg('lease_token')::text;

-- name: CompleteUnload :one
UPDATE unload_requests
SET status = sqlc.arg('status'),
    url = '',
    output_bucket = sqlc.arg('bucket')::text,
    output_key = sqlc.arg('key')::text,
    output_expires_at = NOW() + INTERVAL '24 hours',
    last_error = NULL,
    locked_at = NULL,
    lease_token = NULL,
    updated_at = NOW()
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_in_progress')
  AND lease_token = sqlc.arg('lease_token')::text
RETURNING status;

-- name: FailUnload :one
-- Ends an attempt that failed. A final failure owes the author a notice, which
-- the caller schedules in the same transaction.
UPDATE unload_requests
SET status = CASE
        WHEN sqlc.arg('final')::boolean THEN sqlc.arg('status_failed')::int
        ELSE sqlc.arg('status_created')::int
    END,
    last_error = sqlc.arg('last_error')::text,
    locked_at = NULL,
    lease_token = NULL,
    failure_notification_due_at = CASE WHEN sqlc.arg('final')::boolean THEN NOW() END,
    updated_at = NOW()
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_in_progress')
  AND lease_token = sqlc.arg('lease_token')::text
RETURNING status;

-- name: FailAbandonedUnloads :many
-- Fails requests whose attempt started too long ago to still be running or to
-- be retried. See ReconcileObjects.
UPDATE unload_requests
SET status = sqlc.arg('status_failed'),
    last_error = sqlc.arg('last_error')::text,
    locked_at = NULL,
    lease_token = NULL,
    failure_notification_due_at = NOW(),
    updated_at = NOW()
WHERE status = sqlc.arg('status_in_progress')
  AND locked_at <= NOW() - make_interval(secs => sqlc.arg('abandoned_after_seconds')::int)
RETURNING id::bigint;

-- name: RecordUnloadStagingObject :one
UPDATE unload_requests
SET staging_bucket = sqlc.arg('bucket')::text,
    staging_key = sqlc.arg('key')::text,
    staging_lease_token = sqlc.arg('lease_token')::text,
    staging_created_at = NOW(),
    staging_cleanup_attempts = 0,
    staging_cleanup_retry_not_before = NULL,
    staging_cleanup_last_error = NULL
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_in_progress')
  AND lease_token = sqlc.arg('lease_token')::text
  AND staging_key IS NULL
RETURNING id::bigint;

-- name: ClearUnloadStagingObject :one
-- Forgets a staging object once it is gone, whoever deleted it.
UPDATE unload_requests
SET staging_bucket = NULL,
    staging_key = NULL,
    staging_lease_token = NULL,
    staging_created_at = NULL,
    staging_cleanup_retry_not_before = NULL,
    staging_cleanup_last_error = NULL
WHERE id = sqlc.arg('id')
  AND staging_key = sqlc.arg('key')::text
  AND staging_lease_token = sqlc.arg('lease_token')::text
RETURNING id::bigint;

-- name: NextUnloadStagingCleanup :one
-- A staging object is left over once the attempt that recorded it no longer
-- holds the row. The attempt that holds it removes its own.
SELECT id::bigint AS id, staging_bucket, staging_key, staging_lease_token
FROM unload_requests
WHERE staging_key IS NOT NULL
  AND (staging_cleanup_retry_not_before IS NULL OR staging_cleanup_retry_not_before <= NOW())
  AND NOT (
    status = sqlc.arg('status_in_progress')
    AND lease_token IS NOT DISTINCT FROM staging_lease_token
  )
ORDER BY staging_created_at, id
LIMIT 1;

-- name: FailUnloadStagingCleanup :one
UPDATE unload_requests
SET staging_cleanup_attempts = staging_cleanup_attempts + 1,
    staging_cleanup_retry_not_before = NOW() + make_interval(secs => sqlc.arg('retry_delay_seconds')::int),
    staging_cleanup_last_error = sqlc.arg('last_error')::text
WHERE id = sqlc.arg('id')
  AND staging_key = sqlc.arg('key')::text
  AND staging_lease_token = sqlc.arg('lease_token')::text
RETURNING staging_cleanup_attempts;

-- name: RecordUnloadPublicationObject :one
UPDATE unload_requests
SET publication_bucket = sqlc.arg('bucket')::text,
    publication_key = sqlc.arg('key')::text,
    publication_token = sqlc.arg('publication_token')::text,
    publication_lease_token = sqlc.arg('lease_token')::text,
    publication_created_at = NOW(),
    publication_cleanup_attempts = 0,
    publication_cleanup_retry_not_before = NULL,
    publication_cleanup_last_error = NULL
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_in_progress')
  AND lease_token = sqlc.arg('lease_token')::text
  AND publication_key IS NULL
RETURNING id::bigint;

-- name: ClearUnloadPublicationObject :one
-- Forgets a publication once it is settled: its row completed with it, or the
-- object of an attempt that did not complete is gone.
UPDATE unload_requests
SET publication_bucket = NULL,
    publication_key = NULL,
    publication_token = NULL,
    publication_lease_token = NULL,
    publication_created_at = NULL,
    publication_cleanup_retry_not_before = NULL,
    publication_cleanup_last_error = NULL
WHERE id = sqlc.arg('id')
  AND publication_key = sqlc.arg('key')::text
  AND publication_token = sqlc.arg('publication_token')::text
  AND (NOT sqlc.arg('require_completed')::boolean OR status = sqlc.arg('status_completed'))
RETURNING id::bigint;

-- name: NextUnloadPublicationCleanup :one
-- A publication is left to reconcile once the attempt that recorded it no
-- longer holds the row, or the row completed but did not forget it.
SELECT id::bigint AS id, status, publication_bucket, publication_key, publication_token,
    publication_lease_token, publication_cleanup_attempts
FROM unload_requests
WHERE publication_key IS NOT NULL
  AND (publication_cleanup_retry_not_before IS NULL OR publication_cleanup_retry_not_before <= NOW())
  AND NOT (
    status = sqlc.arg('status_in_progress')
    AND lease_token IS NOT DISTINCT FROM publication_lease_token
  )
ORDER BY publication_created_at, id
LIMIT 1;

-- name: FailUnloadPublicationCleanup :one
UPDATE unload_requests
SET publication_cleanup_attempts = publication_cleanup_attempts + 1,
    publication_cleanup_retry_not_before = NOW() + make_interval(secs => sqlc.arg('retry_delay_seconds')::int),
    publication_cleanup_last_error = sqlc.arg('last_error')::text
WHERE id = sqlc.arg('id')
  AND publication_key = sqlc.arg('key')::text
  AND publication_token = sqlc.arg('publication_token')::text
RETURNING publication_cleanup_attempts, publication_cleanup_retry_not_before;

-- name: GetUnloadCreationNotification :one
-- The request, if its creation was not announced yet.
SELECT id::bigint AS id, request, status, url, author, created_at, updated_at, indicator
FROM unload_requests
WHERE id = sqlc.arg('id')
  AND created_notification_sent_at IS NULL;

-- name: CompleteUnloadCreationNotification :execrows
UPDATE unload_requests
SET created_notification_sent_at = NOW()
WHERE id = sqlc.arg('id')
  AND created_notification_sent_at IS NULL;

-- name: GetUnloadFailureNotification :one
-- The request, if it failed for good and its author was not told yet.
SELECT id::bigint AS id, request, status, url, author, created_at, updated_at, indicator
FROM unload_requests
WHERE id = sqlc.arg('id')
  AND status = sqlc.arg('status_failed')
  AND failure_notification_due_at IS NOT NULL;

-- name: CompleteUnloadFailureNotification :execrows
UPDATE unload_requests
SET failure_notification_due_at = NULL
WHERE id = sqlc.arg('id')
  AND failure_notification_due_at IS NOT NULL;
