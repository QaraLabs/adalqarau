-- +goose Up
-- +goose StatementBegin

-- Remove duplicate indicator_events where consecutive events have same status and reason
-- Keep only the first occurrence in each group of duplicates
DELETE FROM indicator_events
WHERE id IN (
    SELECT id FROM (
        SELECT
            id,
            indicator,
            indicator_id,
            status,
            COALESCE(reason, '') as reason,
            LAG(status) OVER (PARTITION BY indicator, indicator_id ORDER BY id) as prev_status,
            COALESCE(LAG(reason) OVER (PARTITION BY indicator, indicator_id ORDER BY id), '') as prev_reason
        FROM indicator_events
    ) sub
    WHERE status = prev_status
    AND reason = prev_reason
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Cannot restore deleted duplicates
-- +goose StatementEnd
