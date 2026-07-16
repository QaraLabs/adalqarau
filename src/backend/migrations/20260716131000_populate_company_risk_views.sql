-- +goose Up

-- +goose StatementBegin
DO $$
DECLARE
    view_record RECORD;
BEGIN
    FOR view_record IN
        SELECT *
        FROM (VALUES
            (
                'mv_company_risk',
                'idx_mv_company_risk_bin',
                ARRAY['company_bin']::TEXT[]
            ),
            (
                'mv_company_risk_trend',
                'idx_mv_company_risk_trend_company_period',
                ARRAY['company_bin', 'period']::TEXT[]
            )
        ) AS required(view_name, index_name, key_names)
    LOOP
        IF NOT EXISTS (
            SELECT 1
            FROM pg_catalog.pg_class c
            INNER JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
            WHERE n.nspname = 'public'
              AND c.relname = view_record.view_name
              AND c.relkind = 'm'
        ) THEN
            RAISE EXCEPTION 'public.% is missing or is not a materialized view', view_record.view_name;
        END IF;

        IF NOT EXISTS (
            SELECT 1
            FROM pg_catalog.pg_index i
            INNER JOIN pg_catalog.pg_class view_class ON view_class.oid = i.indrelid
            INNER JOIN pg_catalog.pg_namespace n ON n.oid = view_class.relnamespace
            INNER JOIN pg_catalog.pg_class index_class ON index_class.oid = i.indexrelid
            INNER JOIN pg_catalog.pg_namespace index_namespace
              ON index_namespace.oid = index_class.relnamespace
            INNER JOIN pg_catalog.pg_am access_method
              ON access_method.oid = index_class.relam
            WHERE n.nspname = 'public'
              AND view_class.relname = view_record.view_name
              AND index_namespace.nspname = 'public'
              AND index_class.relname = view_record.index_name
              AND index_class.relkind = 'i'
              AND access_method.amname = 'btree'
              AND i.indisunique
              AND i.indisvalid
              AND i.indisready
              AND i.indpred IS NULL
              AND i.indexprs IS NULL
              AND i.indnkeyatts = CARDINALITY(view_record.key_names)
              AND i.indnatts = CARDINALITY(view_record.key_names)
              AND NOT EXISTS (
                  SELECT 1
                  FROM generate_subscripts(view_record.key_names, 1) AS key_position(position)
                  LEFT JOIN pg_catalog.pg_attribute key_attribute
                    ON key_attribute.attrelid = i.indrelid
                   AND key_attribute.attnum = i.indkey[key_position.position - 1]
                   AND NOT key_attribute.attisdropped
                  WHERE key_attribute.attname IS DISTINCT FROM view_record.key_names[key_position.position]
              )
        ) THEN
            RAISE EXCEPTION 'public.% requires exact public btree unique index % with keys %',
                view_record.view_name,
                view_record.index_name,
                view_record.key_names;
        END IF;

        IF NOT (
            SELECT c.relispopulated
            FROM pg_catalog.pg_class c
            INNER JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
            WHERE n.nspname = 'public'
              AND c.relname = view_record.view_name
              AND c.relkind = 'm'
        ) THEN
            EXECUTE format('REFRESH MATERIALIZED VIEW public.%I', view_record.view_name);
        END IF;

        IF NOT (
            SELECT c.relispopulated
            FROM pg_catalog.pg_class c
            INNER JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
            WHERE n.nspname = 'public'
              AND c.relname = view_record.view_name
              AND c.relkind = 'm'
        ) THEN
            RAISE EXCEPTION 'public.% remains unpopulated after refresh', view_record.view_name;
        END IF;
    END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down

-- Populated data is forward-compatible and intentionally retained on application rollback.
SELECT 1;
