-- name: ListAnomalousPricesYears :many
SELECT DISTINCT fin_year
FROM contracts
WHERE fin_year IS NOT NULL
ORDER BY fin_year DESC;

-- name: ListAvailableAnomalousPriceYears :many
SELECT DISTINCT year
FROM indicators.anomalous_prices
WHERE hidden = false
ORDER BY year DESC;

-- name: UpdateAnomalousPriceStatus :exec
WITH updated AS (
    UPDATE indicators.anomalous_prices
    SET
        status = sqlc.arg('status'),
        reason = CASE
            WHEN sqlc.arg('reason_set')::bool THEN sqlc.narg('reason')::text
            WHEN sqlc.arg('status') = 1 THEN NULL
            ELSE reason
        END,
        assigned_to = CASE
            WHEN sqlc.arg('status') = 2 THEN sqlc.arg('username')
            WHEN sqlc.arg('status') = 1 THEN NULL
            ELSE assigned_to
        END
    WHERE id = sqlc.arg('id')
    RETURNING id
), last_event AS (
    SELECT status, reason
    FROM indicator_events
    WHERE indicator = sqlc.arg('indicator')
        AND indicator_id = sqlc.arg('id')
    ORDER BY id DESC
    LIMIT 1
)
INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
SELECT sqlc.arg('indicator'), sqlc.arg('id'), sqlc.arg('status'), sqlc.arg('username'), NOW(), sqlc.narg('reason')
WHERE EXISTS (SELECT 1 FROM updated)
    AND NOT EXISTS (
        SELECT 1 FROM last_event
        WHERE last_event.status = sqlc.arg('status')
            AND COALESCE(last_event.reason, '') = COALESCE(sqlc.narg('reason'), '')
    );
