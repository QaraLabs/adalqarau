-- +goose NO TRANSACTION

-- +goose Up
ALTER TABLE contracts
    ADD COLUMN IF NOT EXISTS deleted INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS sign_date TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS ec_end_date TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS plan_exec_date TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS fakt_exec_date TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS contract_end_date TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS ref_contract_cancel_id BIGINT,
    ADD COLUMN IF NOT EXISTS ref_currency_code TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS exchange_rate NUMERIC NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS ref_contract_status_name TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS ref_contract_status_name_kk TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS ref_contract_cancel_name TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS ref_contract_cancel_name_kk TEXT NOT NULL DEFAULT '';

ALTER TABLE acts
    ADD COLUMN IF NOT EXISTS id BIGINT,
    ADD COLUMN IF NOT EXISTS akt_date TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS number_act TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS approve_date TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS revoke_date TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS create_date_act TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS status_id BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS status_name_ru TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS status_name_kk TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS is_deleted INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS day_overdue INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS sum_avans NUMERIC NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS sum_beginning NUMERIC NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS sum_fine NUMERIC NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS sum_previously NUMERIC NOT NULL DEFAULT 0;

ALTER TABLE contract_payments
    ADD COLUMN IF NOT EXISTS id BIGINT,
    ADD COLUMN IF NOT EXISTS act_id BIGINT,
    ADD COLUMN IF NOT EXISTS create_date TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS currency TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS rate NUMERIC NOT NULL DEFAULT 0;

-- Build every replacement index without blocking writers, while the old primary
-- keys still protect legacy rows during a rolling deployment.
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS acts_source_id_uidx
    ON acts (id) WHERE id IS NOT NULL;
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS acts_legacy_identity_uidx
    ON acts (contract_id, type_act) WHERE id IS NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS acts_contract_id_idx ON acts (contract_id);

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS contract_payments_source_id_uidx
    ON contract_payments (id) WHERE id IS NOT NULL;
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS contract_payments_legacy_identity_uidx
    ON contract_payments (contract_id, pay_date) WHERE id IS NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS contract_payments_contract_id_pay_date_idx
    ON contract_payments (contract_id, pay_date);

-- A failed concurrent build can leave a same-named INVALID index which IF NOT
-- EXISTS would skip on retry. Never remove the old uniqueness guarantees until
-- every replacement identity index is both ready and valid.
-- +goose StatementBegin
DO $$
DECLARE
    invalid_index TEXT;
BEGIN
    SELECT expected.name
    INTO invalid_index
    FROM unnest(ARRAY[
        'acts_source_id_uidx',
        'acts_legacy_identity_uidx',
        'contract_payments_source_id_uidx',
        'contract_payments_legacy_identity_uidx'
    ]) AS expected(name)
    WHERE NOT EXISTS (
        SELECT
        FROM pg_class AS index_relation
        JOIN pg_namespace AS index_namespace
            ON index_namespace.oid = index_relation.relnamespace
        JOIN pg_index AS index_state
            ON index_state.indexrelid = index_relation.oid
        WHERE index_namespace.nspname = 'public'
          AND index_relation.relname = expected.name
          AND index_state.indisready IS TRUE
          AND index_state.indisvalid IS TRUE
    )
    LIMIT 1;

    IF invalid_index IS NOT NULL THEN
        RAISE EXCEPTION
            'contract execution migration refuses to drop legacy primary keys: index % is missing or invalid; drop the invalid index and rerun the migration',
            invalid_index;
    END IF;
END $$;
-- +goose StatementEnd

-- These are short metadata lock operations because all replacement identity indexes are ready.
ALTER TABLE acts DROP CONSTRAINT IF EXISTS acts_pkey;
ALTER TABLE contract_payments DROP CONSTRAINT IF EXISTS contract_payments_pkey;

-- +goose Down
-- Multiple official children may share the old natural key. Recreating those
-- primary keys would either fail or discard data, so rollback is forward repair.
SELECT 1;
