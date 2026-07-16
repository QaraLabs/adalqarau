-- +goose Up

UPDATE public.unload_requests
SET created_notification_sent_at = COALESCE(
    created_at AT TIME ZONE current_setting('TIMEZONE'),
    NOW()
)
WHERE created_notification_sent_at IS NULL;

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM public.unload_requests
        WHERE created_notification_sent_at IS NULL
    ) THEN
        RAISE EXCEPTION 'historical unload creation-notification backfill is incomplete';
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down

-- Historical rows must never become notification-eligible during rollback.
SELECT 1;
