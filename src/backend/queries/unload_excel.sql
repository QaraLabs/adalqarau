-- name: CreateUnloadRequest :one
INSERT INTO unload_requests (request, status, url, author, created_at, updated_at, indicator)
VALUES (sqlc.arg('request')::jsonb, sqlc.arg('status'), sqlc.arg('url'), sqlc.arg('author'), NOW(), NOW(), sqlc.arg('indicator'))
RETURNING id::bigint;

-- name: NotifyUnloadCreated :exec
SELECT pg_notify($1, $2);

-- name: ListUnloadRequests :many
SELECT id::bigint AS id, request, status, url, author, created_at, updated_at, indicator
FROM unload_requests
ORDER BY updated_at DESC;

-- name: ListUnloadRequestsByAuthor :many
SELECT id::bigint AS id, request, status, url, author, created_at, updated_at, indicator
FROM unload_requests
WHERE author = $1
ORDER BY id DESC;

-- name: ClaimNextUnloadRequest :one
WITH next_request AS (
    SELECT id
    FROM unload_requests
    WHERE unload_requests.status = $1
    ORDER BY created_at
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
UPDATE unload_requests ur
SET status = $2, updated_at = NOW()
FROM next_request
WHERE ur.id = next_request.id
RETURNING ur.id::bigint AS id, ur.request, ur.status, ur.url, ur.author, ur.created_at, ur.updated_at, ur.indicator;

-- name: GetNextUnloadRequest :one
SELECT id::bigint AS id, request, status, url, author, created_at, updated_at, indicator
FROM unload_requests
WHERE status = $1
ORDER BY created_at
FOR UPDATE SKIP LOCKED
LIMIT 1;

-- name: GetUnloadRequestByID :one
SELECT id::bigint AS id, request, status, url, author, created_at, updated_at, indicator
FROM unload_requests
WHERE id = $1
LIMIT 1;

-- name: GetUnloadDownloadURL :one
SELECT url
FROM unload_requests
WHERE id = $1;

-- name: UpdateUnloadStatus :exec
UPDATE unload_requests
SET status = $2, updated_at = NOW()
WHERE id = $1;

-- name: CompleteUnload :exec
UPDATE unload_requests
SET status = $2, url = $3, updated_at = NOW()
WHERE id = $1;
