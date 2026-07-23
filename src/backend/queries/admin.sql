-- name: GetAdminUnloadByID :one
SELECT id::bigint AS id, url
FROM unload_requests
WHERE id = sqlc.arg('id')::bigint
LIMIT 1;

-- name: DeleteAdminUnloadByID :one
DELETE FROM unload_requests
WHERE id = sqlc.arg('id')::bigint
RETURNING id::bigint;

-- name: ListAdminUnloadURLs :many
SELECT url
FROM unload_requests
WHERE url IS NOT NULL AND TRIM(url) <> '';

-- name: GetAdminUnloads :many
SELECT id, author, status, indicator, url, created_at, updated_at,
    publication_bucket, publication_key, publication_cleanup_attempts, publication_cleanup_retry_not_before,
    (publication_key IS NOT NULL AND publication_cleanup_last_error IS NOT NULL) AS publication_reconciliation_failed
FROM unload_requests
WHERE (sqlc.narg('author')::text IS NULL
    OR author ILIKE '%' || sqlc.narg('author')::text || '%')
ORDER BY created_at DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountAdminUnloads :one
SELECT COUNT(*)::bigint
FROM unload_requests
WHERE (sqlc.narg('author')::text IS NULL
    OR author ILIKE '%' || sqlc.narg('author')::text || '%');

-- name: ListCompanyReportStorageObjects :many
SELECT bucket, object_key
FROM company_reports
WHERE TRIM(object_key) <> '';

-- name: TruncateExportTables :exec
TRUNCATE TABLE unload_requests, company_reports RESTART IDENTITY;

-- name: GetCompanyReportByID :one
SELECT id, bin, report_date, regions_scope, indicators_scope,
    bucket, object_key, created_by, created_at, updated_at, is_deleted
FROM company_reports
WHERE id = sqlc.arg('id')
LIMIT 1;

-- name: DeleteCompanyReportByID :one
DELETE FROM company_reports
WHERE id = sqlc.arg('id')
RETURNING id;

-- name: GetAdminCompanyReports :many
SELECT id, bin, report_date, regions_scope, indicators_scope,
    bucket, object_key, created_by, created_at, updated_at, is_deleted
FROM company_reports
WHERE (sqlc.narg('bin')::text IS NULL
    OR bin ILIKE '%' || sqlc.narg('bin')::text || '%')
    AND (sqlc.narg('is_deleted')::bool IS NULL OR is_deleted = sqlc.narg('is_deleted')::bool)
ORDER BY created_at DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountAdminCompanyReports :one
SELECT COUNT(*)::bigint
FROM company_reports
WHERE (sqlc.narg('bin')::text IS NULL
    OR bin ILIKE '%' || sqlc.narg('bin')::text || '%')
    AND (sqlc.narg('is_deleted')::bool IS NULL OR is_deleted = sqlc.narg('is_deleted')::bool);

-- name: GetAdminRecentUserActions :many
SELECT
    ie.id,
    ie.login,
    COALESCE(u.name, ie.login) AS full_name,
    ie.indicator,
    ie.indicator_id,
    ie.joint_bidder_arity,
    ie.status,
    ie.reason,
    ie.created_at,
    ie.id = (
        SELECT MAX(ie2.id)
        FROM indicator_events ie2
        WHERE ie2.indicator = ie.indicator
            AND ie2.indicator_id = ie.indicator_id
            AND ie2.joint_bidder_arity IS NOT DISTINCT FROM ie.joint_bidder_arity
    ) AS is_latest
FROM indicator_events ie
LEFT JOIN users u ON ie.login = u.username
WHERE (sqlc.narg('login')::text IS NULL
    OR ie.login ILIKE '%' || sqlc.narg('login')::text || '%'
    OR u.name ILIKE '%' || sqlc.narg('login')::text || '%')
ORDER BY ie.created_at DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountAdminRecentUserActions :one
SELECT COUNT(*)::bigint
FROM indicator_events ie
LEFT JOIN users u ON ie.login = u.username
WHERE (sqlc.narg('login')::text IS NULL
    OR ie.login ILIKE '%' || sqlc.narg('login')::text || '%'
    OR u.name ILIKE '%' || sqlc.narg('login')::text || '%');
