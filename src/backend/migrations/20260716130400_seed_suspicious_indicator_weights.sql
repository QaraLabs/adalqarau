-- +goose Up

-- +goose StatementBegin
DO $$
BEGIN
    IF to_regclass('public.indicator_weights') IS NULL THEN
        RAISE EXCEPTION 'public.indicator_weights is required';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM (VALUES
            ('indicator_id', 'text'::regtype),
            ('base_weight', 'double precision'::regtype),
            ('learned_weight', 'double precision'::regtype),
            ('previous_learned_weight', 'double precision'::regtype),
            ('feedback_count', 'integer'::regtype),
            ('precision', 'double precision'::regtype),
            ('phase', 'text'::regtype),
            ('updated_at', 'timestamp with time zone'::regtype)
        ) AS expected(column_name, type_oid)
        LEFT JOIN pg_catalog.pg_attribute a
          ON a.attrelid = 'public.indicator_weights'::regclass
         AND a.attname = expected.column_name
         AND NOT a.attisdropped
        WHERE a.attname IS NULL
           OR a.atttypid <> expected.type_oid
           OR NOT a.attnotnull
    ) THEN
        RAISE EXCEPTION 'indicator_weights has incompatible catalog definitions';
    END IF;
END
$$;
-- +goose StatementEnd

INSERT INTO indicator_weights (
    indicator_id,
    base_weight,
    learned_weight,
    previous_learned_weight,
    feedback_count,
    precision,
    phase,
    updated_at
)
VALUES
    ('low_competition', 0.25, 0.25, 0.25, 0, 0, 'PRECISION', NOW()),
    ('price_deviation', 0.20, 0.20, 0.20, 0, 0, 'PRECISION', NOW()),
    ('fragmentation_risk', 0.20, 0.20, 0.20, 0, 0, 'PRECISION', NOW()),
    ('link_concentration', 0.20, 0.20, 0.20, 0, 0, 'PRECISION', NOW()),
    ('historical_issues', 0.15, 0.15, 0.15, 0, 0, 'PRECISION', NOW())
ON CONFLICT (indicator_id) DO NOTHING;

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT required.indicator_id
        FROM (VALUES
            ('low_competition'),
            ('price_deviation'),
            ('fragmentation_risk'),
            ('link_concentration'),
            ('historical_issues')
        ) AS required(indicator_id)
        LEFT JOIN indicator_weights weights USING (indicator_id)
        WHERE weights.indicator_id IS NULL
           OR weights.updated_at IS NULL
    ) THEN
        RAISE EXCEPTION 'required indicator weights are missing or have invalid timestamps';
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down

-- Seeded rows are retained because deleting learned weights is not a safe rollback.
SELECT 1;
