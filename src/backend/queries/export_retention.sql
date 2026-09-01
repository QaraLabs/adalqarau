-- name: ListExpiredUnloadObjects :many
SELECT id::bigint AS id, output_bucket, output_key
FROM unload_requests
WHERE output_expires_at <= NOW()
  AND output_bucket IS NOT NULL
  AND output_key IS NOT NULL
ORDER BY output_expires_at, id
LIMIT sqlc.arg('batch_size');

-- name: ClearExpiredUnloadObject :execrows
UPDATE unload_requests
SET output_bucket = NULL,
    output_key = NULL,
    output_expires_at = NULL,
    updated_at = NOW()
WHERE id = sqlc.arg('id')
  AND output_bucket = sqlc.arg('bucket')::text
  AND output_key = sqlc.arg('key')::text
  AND output_expires_at <= NOW();

-- name: ListExpiredCompanyReportObjects :many
SELECT id, bucket, object_key
FROM company_reports
WHERE expires_at <= NOW()
  AND is_deleted = false
ORDER BY expires_at, id
LIMIT sqlc.arg('batch_size');

-- name: MarkExpiredCompanyReportDeleted :execrows
UPDATE company_reports
SET is_deleted = true,
    updated_at = NOW()
WHERE id = sqlc.arg('id')
  AND bucket = sqlc.arg('bucket')::text
  AND object_key = sqlc.arg('key')::text
  AND expires_at <= NOW()
  AND is_deleted = false;
