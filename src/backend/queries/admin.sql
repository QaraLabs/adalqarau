-- name: GetAdminUnloadByID :one
SELECT id::bigint AS id, url, output_bucket, output_key
FROM unload_requests
WHERE id = sqlc.arg('id')::bigint
LIMIT 1;

-- name: DeleteAdminUnloadByID :one
WITH deleted AS (
    DELETE FROM unload_requests
    WHERE id = sqlc.arg('id')::bigint
    RETURNING id, output_bucket, output_key, staging_bucket, staging_key,
        publication_bucket, publication_key
), queued AS (
    INSERT INTO export_object_cleanup_queue (bucket, object_key)
    SELECT DISTINCT COALESCE(NULLIF(TRIM(objects.bucket), ''), sqlc.arg('default_bucket')::text),
        TRIM(objects.object_key)
    FROM deleted
    CROSS JOIN LATERAL (VALUES
        (output_bucket, output_key),
        (staging_bucket, staging_key),
        (publication_bucket, publication_key)
    ) AS objects(bucket, object_key)
    WHERE NULLIF(TRIM(objects.object_key), '') IS NOT NULL
    ON CONFLICT (bucket, object_key) DO NOTHING
    RETURNING id
)
SELECT deleted.id::bigint AS id
FROM deleted
CROSS JOIN (SELECT COUNT(*) FROM queued) AS queued_count;

-- name: GetAdminUnloads :many
SELECT id, author, status, indicator, url, output_bucket, output_key, created_at, updated_at,
    publication_bucket, publication_key, publication_cleanup_attempts, publication_cleanup_retry_not_before,
    (publication_key IS NOT NULL AND publication_cleanup_last_error IS NOT NULL) AS publication_reconciliation_failed
FROM unload_requests
WHERE (sqlc.narg('author')::text IS NULL
    OR author ILIKE '%' || sqlc.narg('author')::text || '%')
ORDER BY created_at DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count')::bigint;

-- name: CountAdminUnloads :one
SELECT COUNT(*)::bigint
FROM unload_requests
WHERE (sqlc.narg('author')::text IS NULL
    OR author ILIKE '%' || sqlc.narg('author')::text || '%');

-- name: DeleteAllExportsAndQueue :one
WITH deleted_unloads AS (
    DELETE FROM unload_requests
    RETURNING id, output_bucket, output_key, staging_bucket, staging_key,
        publication_bucket, publication_key
), deleted_reports AS (
    DELETE FROM company_reports
    RETURNING id, bucket, object_key
), queued AS (
    INSERT INTO export_object_cleanup_queue (bucket, object_key)
    SELECT DISTINCT COALESCE(NULLIF(TRIM(objects.bucket), ''), sqlc.arg('default_bucket')::text),
        TRIM(objects.object_key)
    FROM (
        SELECT output_bucket AS bucket, output_key AS object_key FROM deleted_unloads
        UNION ALL SELECT staging_bucket, staging_key FROM deleted_unloads
        UNION ALL SELECT publication_bucket, publication_key FROM deleted_unloads
        UNION ALL SELECT bucket, object_key FROM deleted_reports
    ) AS objects
    WHERE NULLIF(TRIM(objects.object_key), '') IS NOT NULL
    ON CONFLICT (bucket, object_key) DO NOTHING
    RETURNING id
)
SELECT (SELECT COUNT(*) FROM deleted_unloads)::bigint +
       (SELECT COUNT(*) FROM deleted_reports)::bigint +
       (SELECT COUNT(*) FROM queued)::bigint AS deleted_rows;

-- name: GetCompanyReportByID :one
SELECT id, bin, report_date, regions_scope, indicators_scope,
    bucket, object_key, created_by, created_at, updated_at, is_deleted
FROM company_reports
WHERE id = sqlc.arg('id')
LIMIT 1;

-- name: DeleteAdminCompanyReportByID :one
WITH deleted AS (
    DELETE FROM company_reports
    WHERE company_reports.id = sqlc.arg('id')
    RETURNING id, bucket, object_key
), queued AS (
    INSERT INTO export_object_cleanup_queue (bucket, object_key)
    SELECT COALESCE(NULLIF(TRIM(bucket), ''), sqlc.arg('default_bucket')::text), TRIM(object_key)
    FROM deleted
    WHERE NULLIF(TRIM(object_key), '') IS NOT NULL
    ON CONFLICT (bucket, object_key) DO NOTHING
    RETURNING id
)
SELECT deleted.id
FROM deleted
CROSS JOIN (SELECT COUNT(*) FROM queued) AS queued_count;

-- name: DeleteCompanyReportByID :one
DELETE FROM company_reports
WHERE id = sqlc.arg('id')
RETURNING id;

-- name: ListQueuedExportObjects :many
SELECT id, bucket, object_key
FROM export_object_cleanup_queue
ORDER BY id
LIMIT sqlc.arg('batch_size');

-- name: ClearQueuedExportObject :execrows
DELETE FROM export_object_cleanup_queue
WHERE id = sqlc.arg('id');

-- name: GetAdminCompanyReports :many
SELECT id, bin, report_date, regions_scope, indicators_scope,
    bucket, object_key, created_by, created_at, updated_at, is_deleted
FROM company_reports
WHERE (sqlc.narg('bin')::text IS NULL
    OR bin ILIKE '%' || sqlc.narg('bin')::text || '%')
    AND (sqlc.narg('is_deleted')::bool IS NULL OR is_deleted = sqlc.narg('is_deleted')::bool)
ORDER BY created_at DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count')::bigint;

-- name: CountAdminCompanyReports :one
SELECT COUNT(*)::bigint
FROM company_reports
WHERE (sqlc.narg('bin')::text IS NULL
    OR bin ILIKE '%' || sqlc.narg('bin')::text || '%')
    AND (sqlc.narg('is_deleted')::bool IS NULL OR is_deleted = sqlc.narg('is_deleted')::bool);
