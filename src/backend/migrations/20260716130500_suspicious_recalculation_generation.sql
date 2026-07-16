-- +goose Up

CREATE TABLE IF NOT EXISTS suspicious_recalculation_state (
    singleton BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (singleton),
    requested_generation BIGINT NOT NULL DEFAULT 0 CHECK (requested_generation >= 0),
    processed_generation BIGINT NOT NULL DEFAULT 0 CHECK (
        processed_generation >= 0 AND processed_generation <= requested_generation
    ),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM (VALUES
            ('singleton', 'boolean'::regtype),
            ('requested_generation', 'bigint'::regtype),
            ('processed_generation', 'bigint'::regtype),
            ('updated_at', 'timestamp with time zone'::regtype)
        ) AS expected(column_name, type_oid)
        LEFT JOIN pg_catalog.pg_attribute a
          ON a.attrelid = 'public.suspicious_recalculation_state'::regclass
         AND a.attname = expected.column_name
         AND NOT a.attisdropped
        WHERE a.attname IS NULL
           OR a.atttypid <> expected.type_oid
           OR NOT a.attnotnull
    ) THEN
        RAISE EXCEPTION 'suspicious_recalculation_state has incompatible catalog definitions';
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM pg_catalog.pg_index i
        INNER JOIN pg_catalog.pg_attribute a
          ON a.attrelid = i.indrelid
         AND a.attname = 'singleton'
         AND a.attnum = i.indkey[0]
        WHERE i.indrelid = 'public.suspicious_recalculation_state'::regclass
          AND i.indisprimary
          AND i.indisunique
          AND i.indisvalid
          AND i.indisready
          AND i.indpred IS NULL
          AND i.indexprs IS NULL
          AND i.indnkeyatts = 1
    ) THEN
        RAISE EXCEPTION 'suspicious_recalculation_state requires a ready singleton primary key';
    END IF;
END
$$;
-- +goose StatementEnd

INSERT INTO suspicious_recalculation_state (
    singleton,
    requested_generation,
    processed_generation,
    updated_at
)
VALUES (TRUE, 0, 0, NOW())
ON CONFLICT (singleton) DO NOTHING;

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM suspicious_recalculation_state
        WHERE singleton = TRUE
          AND requested_generation >= 0
          AND processed_generation >= 0
          AND processed_generation <= requested_generation
    ) THEN
        RAISE EXCEPTION 'suspicious_recalculation_state singleton row is missing or invalid';
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down

-- The singleton is retained so an older binary can be restored without losing queued work.
SELECT 1;
