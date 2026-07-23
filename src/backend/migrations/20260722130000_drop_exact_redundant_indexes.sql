-- +goose NO TRANSACTION
-- +goose Up

-- +goose StatementBegin
DO $$
DECLARE
    expected record;
    keeper_index_oid oid;
    key_attnums smallint[];
    key_position integer;
    table_oid oid;
    target_index_oid oid;
BEGIN
    FOR expected IN
        SELECT *
        FROM (VALUES
            (
                'public'::text,
                'tender_participants'::text,
                'idx_tender_participants_trd_supplier'::text,
                ARRAY['trd_buy_id', 'supplier_bin']::text[],
                'idx_tender_participants_trd_buy_bin_suspicious'::text,
                NULL::"char"
            ),
            (
                'public'::text,
                'contract_payments'::text,
                'idx_contract_payments_contract_id_pay_date'::text,
                ARRAY['contract_id', 'pay_date']::text[],
                NULL::text,
                'p'::"char"
            ),
            (
                'public'::text,
                'acts'::text,
                'idx_acts_contract_id_type_act'::text,
                ARRAY['contract_id', 'type_act']::text[],
                NULL::text,
                'p'::"char"
            ),
            (
                'public'::text,
                'ref_enstru_registry'::text,
                'idx_ref_enstru_registry_code'::text,
                ARRAY['ref_enstru_code']::text[],
                NULL::text,
                'u'::"char"
            ),
            (
                'public'::text,
                'enstru_price_data'::text,
                'idx_enstru_price_data_lookup'::text,
                ARRAY['ref_enstru_code', 'ref_units_code', 'year']::text[],
                NULL::text,
                'u'::"char"
            )
        ) AS definitions(
            schema_name,
            table_name,
            target_index_name,
            key_names,
            keeper_index_name,
            keeper_constraint_type
        )
    LOOP
        table_oid := to_regclass(format('%I.%I', expected.schema_name, expected.table_name));
        IF table_oid IS NULL THEN
            RAISE EXCEPTION 'required table %.% is missing', expected.schema_name, expected.table_name;
        END IF;

        SELECT array_agg(attribute_catalog.attnum::smallint ORDER BY key_name.ordinality)
        INTO key_attnums
        FROM unnest(expected.key_names) WITH ORDINALITY AS key_name(name, ordinality)
        INNER JOIN pg_catalog.pg_attribute attribute_catalog
          ON attribute_catalog.attrelid = table_oid
         AND attribute_catalog.attname = key_name.name
         AND attribute_catalog.attnum > 0
         AND NOT attribute_catalog.attisdropped;

        IF cardinality(key_attnums) IS DISTINCT FROM cardinality(expected.key_names) THEN
            RAISE EXCEPTION '%.% does not have the expected key columns %',
                expected.schema_name,
                expected.table_name,
                expected.key_names;
        END IF;

        IF expected.keeper_index_name IS NOT NULL THEN
            keeper_index_oid := to_regclass(format(
                '%I.%I',
                expected.schema_name,
                expected.keeper_index_name
            ));
        ELSE
            SELECT constraint_catalog.conindid
            INTO keeper_index_oid
            FROM pg_catalog.pg_constraint constraint_catalog
            WHERE constraint_catalog.conrelid = table_oid
              AND constraint_catalog.contype = expected.keeper_constraint_type
              AND constraint_catalog.convalidated
              AND NOT constraint_catalog.condeferrable
              AND NOT constraint_catalog.condeferred
              AND constraint_catalog.conkey = key_attnums;
        END IF;

        IF keeper_index_oid IS NULL OR NOT EXISTS (
            SELECT 1
            FROM pg_catalog.pg_class index_class
            INNER JOIN pg_catalog.pg_namespace index_namespace
              ON index_namespace.oid = index_class.relnamespace
            INNER JOIN pg_catalog.pg_index index_catalog
              ON index_catalog.indexrelid = index_class.oid
            INNER JOIN pg_catalog.pg_am access_method
              ON access_method.oid = index_class.relam
            WHERE index_class.oid = keeper_index_oid
              AND index_namespace.nspname = expected.schema_name
              AND index_class.relkind = 'i'
              AND index_catalog.indrelid = table_oid
              AND access_method.amname = 'btree'
              AND index_catalog.indisvalid
              AND index_catalog.indisready
              AND index_catalog.indislive
              AND index_catalog.indisunique = (expected.keeper_constraint_type IS NOT NULL)
              AND index_catalog.indisprimary = COALESCE(expected.keeper_constraint_type = 'p', FALSE)
              AND NOT index_catalog.indisexclusion
              AND index_catalog.indnkeyatts = cardinality(expected.key_names)
              AND index_catalog.indnatts = cardinality(expected.key_names)
              AND index_catalog.indexprs IS NULL
              AND index_catalog.indpred IS NULL
        ) THEN
            RAISE EXCEPTION 'retained index for %.% keys % is missing or structurally incompatible',
                expected.schema_name,
                expected.table_name,
                expected.key_names;
        END IF;

        FOR key_position IN 1..cardinality(expected.key_names)
        LOOP
            IF pg_get_indexdef(keeper_index_oid, key_position, FALSE)
                IS DISTINCT FROM expected.key_names[key_position]
            THEN
                RAISE EXCEPTION 'retained index for %.% has an incompatible key at position %',
                    expected.schema_name,
                    expected.table_name,
                    key_position;
            END IF;
        END LOOP;

        target_index_oid := to_regclass(format(
            '%I.%I',
            expected.schema_name,
            expected.target_index_name
        ));
        IF target_index_oid IS NULL THEN
            CONTINUE;
        END IF;

        IF EXISTS (
            SELECT 1
            FROM pg_catalog.pg_constraint constraint_catalog
            WHERE constraint_catalog.conindid = target_index_oid
        ) THEN
            RAISE EXCEPTION '% is owned by a constraint and must not be dropped', expected.target_index_name;
        END IF;

        IF NOT EXISTS (
            SELECT 1
            FROM pg_catalog.pg_class target_class
            INNER JOIN pg_catalog.pg_namespace target_namespace
              ON target_namespace.oid = target_class.relnamespace
            INNER JOIN pg_catalog.pg_index target_catalog
              ON target_catalog.indexrelid = target_class.oid
            INNER JOIN pg_catalog.pg_am target_access_method
              ON target_access_method.oid = target_class.relam
            INNER JOIN pg_catalog.pg_index keeper_catalog
              ON keeper_catalog.indexrelid = keeper_index_oid
            WHERE target_class.oid = target_index_oid
              AND target_namespace.nspname = expected.schema_name
              AND target_class.relkind = 'i'
              AND target_catalog.indrelid = table_oid
              AND target_access_method.amname = 'btree'
              -- An interrupted DROP INDEX CONCURRENTLY can leave validity,
              -- readiness, or liveness false. Exact identity is the repair guard.
              AND NOT target_catalog.indisunique
              AND NOT target_catalog.indisprimary
              AND NOT target_catalog.indisexclusion
              AND target_catalog.indnkeyatts = cardinality(expected.key_names)
              AND target_catalog.indnatts = cardinality(expected.key_names)
              AND target_catalog.indexprs IS NULL
              AND target_catalog.indpred IS NULL
              AND target_catalog.indkey = keeper_catalog.indkey
              AND target_catalog.indcollation = keeper_catalog.indcollation
              AND target_catalog.indclass = keeper_catalog.indclass
              AND target_catalog.indoption = keeper_catalog.indoption
        ) THEN
            RAISE EXCEPTION '% exists but is not the validated exact redundant index', expected.target_index_name;
        END IF;

        FOR key_position IN 1..cardinality(expected.key_names)
        LOOP
            IF pg_get_indexdef(target_index_oid, key_position, FALSE)
                IS DISTINCT FROM expected.key_names[key_position]
            THEN
                RAISE EXCEPTION '% has an incompatible key at position %',
                    expected.target_index_name,
                    key_position;
            END IF;
        END LOOP;
    END LOOP;
END
$$;
-- +goose StatementEnd

DROP INDEX CONCURRENTLY IF EXISTS public.idx_tender_participants_trd_supplier;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_contract_payments_contract_id_pay_date;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_acts_contract_id_type_act;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_ref_enstru_registry_code;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_enstru_price_data_lookup;

-- +goose StatementBegin
DO $$
DECLARE
    index_name text;
BEGIN
    FOREACH index_name IN ARRAY ARRAY[
        'idx_tender_participants_trd_supplier',
        'idx_contract_payments_contract_id_pay_date',
        'idx_acts_contract_id_type_act',
        'idx_ref_enstru_registry_code',
        'idx_enstru_price_data_lookup'
    ]
    LOOP
        IF to_regclass(format('public.%I', index_name)) IS NOT NULL THEN
            RAISE EXCEPTION 'redundant index public.% still exists after concurrent removal', index_name;
        END IF;
    END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down

-- Exact duplicate indexes remain removed during application rollback. Reapply this
-- migration to validate the retained indexes and forward-repair a partial Up.
SELECT 1;
