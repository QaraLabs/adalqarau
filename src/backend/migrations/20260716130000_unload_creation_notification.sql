-- +goose Up

-- +goose StatementBegin
DO $$
BEGIN
    IF to_regclass('public.unload_requests') IS NULL THEN
        RAISE EXCEPTION 'public.unload_requests is required';
    END IF;
END
$$;
-- +goose StatementEnd

ALTER TABLE public.unload_requests
    ADD COLUMN IF NOT EXISTS created_notification_sent_at TIMESTAMPTZ DEFAULT NOW(),
    ADD COLUMN IF NOT EXISTS created_notification_attempts INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS created_notification_retry_not_before TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS created_notification_lease_token TEXT,
    ADD COLUMN IF NOT EXISTS created_notification_lease_expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS created_notification_locked_by TEXT,
    ADD COLUMN IF NOT EXISTS created_notification_last_error TEXT;

ALTER TABLE public.unload_requests
    ALTER COLUMN created_notification_sent_at SET DEFAULT NOW();

-- +goose StatementBegin
DO $$
DECLARE
    marker_default TEXT;
    attempts_default TEXT;
BEGIN
    IF EXISTS (
        SELECT 1
        FROM (VALUES
            ('created_notification_sent_at', 'timestamp with time zone'::regtype, FALSE),
            ('created_notification_attempts', 'integer'::regtype, TRUE),
            ('created_notification_retry_not_before', 'timestamp with time zone'::regtype, FALSE),
            ('created_notification_lease_token', 'text'::regtype, FALSE),
            ('created_notification_lease_expires_at', 'timestamp with time zone'::regtype, FALSE),
            ('created_notification_locked_by', 'text'::regtype, FALSE),
            ('created_notification_last_error', 'text'::regtype, FALSE)
        ) AS expected(column_name, type_oid, is_not_null)
        LEFT JOIN pg_catalog.pg_attribute a
          ON a.attrelid = 'public.unload_requests'::regclass
         AND a.attname = expected.column_name
         AND NOT a.attisdropped
        WHERE a.attname IS NULL
           OR a.atttypid <> expected.type_oid
           OR a.attnotnull <> expected.is_not_null
    ) THEN
        RAISE EXCEPTION 'unload_requests creation-notification columns have incompatible catalog definitions';
    END IF;

    SELECT pg_get_expr(d.adbin, d.adrelid)
    INTO marker_default
    FROM pg_catalog.pg_attribute a
    INNER JOIN pg_catalog.pg_attrdef d
      ON d.adrelid = a.attrelid AND d.adnum = a.attnum
    WHERE a.attrelid = 'public.unload_requests'::regclass
      AND a.attname = 'created_notification_sent_at'
      AND NOT a.attisdropped;

    IF marker_default IS NULL OR LOWER(REGEXP_REPLACE(marker_default, '[[:space:]]+', '', 'g')) NOT IN (
        'now()',
        'current_timestamp'
    ) THEN
        RAISE EXCEPTION 'unload_requests.created_notification_sent_at must default to current time, got %', marker_default;
    END IF;

    SELECT pg_get_expr(d.adbin, d.adrelid)
    INTO attempts_default
    FROM pg_catalog.pg_attribute a
    INNER JOIN pg_catalog.pg_attrdef d
      ON d.adrelid = a.attrelid AND d.adnum = a.attnum
    WHERE a.attrelid = 'public.unload_requests'::regclass
      AND a.attname = 'created_notification_attempts'
      AND NOT a.attisdropped;

    IF attempts_default IS DISTINCT FROM '0' THEN
        RAISE EXCEPTION 'unload_requests.created_notification_attempts must default to 0, got %', attempts_default;
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down

-- These additive columns are retained so rolling an application binary back is harmless.
SELECT 1;
