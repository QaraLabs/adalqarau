-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE
    deleted_rows INTEGER;
BEGIN
    FOR batch_number IN 1..20 LOOP
        WITH batch AS (
            SELECT id
            FROM scheduled_runs
            WHERE status IN ('completed', 'failed')
            ORDER BY id
            LIMIT 5000
        )
        DELETE FROM scheduled_runs run
        USING batch
        WHERE run.id = batch.id;

        GET DIAGNOSTICS deleted_rows = ROW_COUNT;
        EXIT WHEN deleted_rows < 5000;
    END LOOP;

    IF EXISTS (
        SELECT 1
        FROM scheduled_runs
        WHERE status IN ('completed', 'failed')
    ) THEN
        RAISE EXCEPTION 'scheduled run history exceeds cleanup limit';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Intentionally irreversible: cleared execution history cannot be restored.
SELECT 1;
