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

-- name: UpsertDailyCompanyReport :exec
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
	updated_at = NOW();


-- name: ListCompanyRiskMaterializedViewStatus :many
WITH required(view_name, index_name) AS (
	SELECT views.view_name, indexes.index_name
	FROM UNNEST(sqlc.arg('view_names')::text[]) WITH ORDINALITY AS views(view_name, position)
	INNER JOIN UNNEST(sqlc.arg('index_names')::text[]) WITH ORDINALITY AS indexes(index_name, position)
		USING (position)
)
SELECT
	required.view_name::text AS matviewname,
	required.index_name::text AS indexname,
	COALESCE(c.relkind = 'm', FALSE)::boolean AS is_materialized_view,
	COALESCE(c.relispopulated, FALSE)::boolean AS ispopulated,
	EXISTS (
		SELECT 1
		FROM pg_catalog.pg_index i
		INNER JOIN pg_catalog.pg_class idx ON idx.oid = i.indexrelid
		INNER JOIN pg_catalog.pg_namespace idx_namespace ON idx_namespace.oid = idx.relnamespace
		INNER JOIN pg_catalog.pg_am access_method ON access_method.oid = idx.relam
		WHERE i.indrelid = c.oid
			AND idx_namespace.nspname = sqlc.arg('schema_name')
			AND idx.relname = required.index_name
			AND idx.relkind = 'i'
			AND access_method.amname = 'btree'
			AND i.indisunique
			AND i.indisvalid
			AND i.indisready
			AND i.indpred IS NULL
			AND i.indexprs IS NULL
			AND i.indnkeyatts = CASE required.view_name
				WHEN 'mv_company_risk' THEN 1
				WHEN 'mv_company_risk_trend' THEN 2
				ELSE 0
			END
			AND i.indnatts = i.indnkeyatts
			AND NOT EXISTS (
				SELECT 1
				FROM UNNEST(CASE required.view_name
					WHEN 'mv_company_risk' THEN ARRAY['company_bin']::text[]
					WHEN 'mv_company_risk_trend' THEN ARRAY['company_bin', 'period']::text[]
					ELSE ARRAY[]::text[]
				END) WITH ORDINALITY AS expected_key(column_name, position)
				LEFT JOIN pg_catalog.pg_attribute key_attribute
					ON key_attribute.attrelid = i.indrelid
					AND key_attribute.attnum = i.indkey[expected_key.position::integer - 1]
					AND NOT key_attribute.attisdropped
				WHERE key_attribute.attname IS DISTINCT FROM expected_key.column_name
			)
	)::boolean AS has_exact_ready_unique_index
FROM required
LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = sqlc.arg('schema_name')
LEFT JOIN pg_catalog.pg_class c
	ON c.relnamespace = n.oid
	AND c.relname = required.view_name
ORDER BY required.view_name;
