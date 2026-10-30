-- name: ListIndicatorAccessFlags :many
SELECT indicator, enabled, allowed_role_ids, description, updated_at
FROM indicator_access_flags
ORDER BY indicator;

-- name: UpdateIndicatorAccessFlag :one
UPDATE indicator_access_flags
SET enabled = sqlc.arg('enabled')::boolean,
    allowed_role_ids = sqlc.arg('allowed_role_ids')::integer[],
    description = sqlc.arg('description')::text,
    updated_at = NOW()
WHERE indicator = sqlc.arg('indicator')::text
RETURNING indicator, enabled, allowed_role_ids, description, updated_at;

-- name: CanAccessIndicator :one
SELECT COALESCE(
    (
        SELECT enabled
            AND (
                CARDINALITY(allowed_role_ids) = 0
                OR allowed_role_ids && COALESCE(sqlc.arg('role_ids')::integer[], '{}'::integer[])
            )
        FROM indicator_access_flags
        WHERE indicator = sqlc.arg('indicator')::text
    ),
    false
)::boolean;

-- name: CheckIndicatorAccessFlags :many
SELECT
    indicator,
    enabled,
    allowed_role_ids,
    description,
    updated_at,
    (
        enabled
        AND (
            CARDINALITY(allowed_role_ids) = 0
            OR allowed_role_ids && COALESCE(sqlc.arg('role_ids')::integer[], '{}'::integer[])
        )
    )::boolean AS accessible
FROM indicator_access_flags
ORDER BY indicator;

