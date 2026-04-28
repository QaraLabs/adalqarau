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
WHERE id = $1
LIMIT 1;

-- name: DeleteCompanyReportByID :one
DELETE FROM company_reports
WHERE id = $1
RETURNING id;
