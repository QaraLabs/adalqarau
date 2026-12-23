-- name: GetDailyCompanyReport :one
SELECT bucket, object_key, created_at, expires_at
FROM company_reports
WHERE bin = sqlc.arg(bin)::text
	AND report_date = sqlc.arg(report_date)::date
	AND regions_scope = sqlc.arg(regions_scope)::text
	AND indicators_scope = sqlc.arg(indicators_scope)::text
	AND is_deleted = false
	AND expires_at > NOW()
LIMIT 1;


-- name: ListUserCompanyReports :many
SELECT id, bin, report_date, regions_scope, indicators_scope, bucket, object_key, created_at, expires_at
FROM company_reports
WHERE (created_by = sqlc.arg(created_by)::text
    OR EXISTS (
        SELECT 1 FROM company_report_requesters requester
        WHERE requester.report_id = company_reports.id
            AND requester.requested_by = sqlc.arg(created_by)::text
    ))
	AND is_deleted = false
ORDER BY created_at DESC;

-- name: AddCompanyReportRequester :execrows
INSERT INTO company_report_requesters (report_id, requested_by)
SELECT id, sqlc.arg(requested_by)::text
FROM company_reports
WHERE bucket = sqlc.arg(bucket)::text
    AND object_key = sqlc.arg(object_key)::text
    AND is_deleted = false
    AND expires_at > NOW()
ON CONFLICT (report_id, requested_by)
DO UPDATE SET requested_by = EXCLUDED.requested_by;

-- name: PublishDailyCompanyReport :execrows
-- Two requests for one report can render it at the same time. The first one
-- published stays, because its link may already be in use; a row is replaced
-- only when its file is gone. Zero rows mean that another report is published.
INSERT INTO company_reports (
	bin,
	report_date,
	regions_scope,
	indicators_scope,
	bucket,
	object_key,
	is_deleted,
	created_by,
	created_at,
	updated_at,
	expires_at
)
VALUES (
	sqlc.arg(bin)::text,
	sqlc.arg(report_date)::date,
	sqlc.arg(regions_scope)::text,
	sqlc.arg(indicators_scope)::text,
	sqlc.arg(bucket)::text,
	sqlc.arg(object_key)::text,
	false,
	sqlc.arg(created_by)::text,
	NOW(),
	NOW(),
	NOW() + INTERVAL '24 hours'
)
ON CONFLICT (bin, report_date, regions_scope, indicators_scope)
DO UPDATE SET
	bucket = EXCLUDED.bucket,
	object_key = EXCLUDED.object_key,
	is_deleted = false,
	created_by = EXCLUDED.created_by,
	created_at = EXCLUDED.created_at,
	expires_at = EXCLUDED.expires_at,
	updated_at = NOW()
WHERE company_reports.is_deleted
	OR company_reports.expires_at <= NOW()
	OR company_reports.object_key = sqlc.arg(missing_object_key)::text;


