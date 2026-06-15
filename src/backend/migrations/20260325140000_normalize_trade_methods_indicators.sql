-- +goose Up
-- +goose NO TRANSACTION
-- Add trade_method_id to all indicator tables using the same ref_trade_methods lookup.
-- The trigger reuses the same function created in the contracts migration.
-- GetAvailableFaktTradeMethods queries can then use ref_trade_methods + EXISTS
-- instead of DISTINCT on the full text column.

ALTER TABLE indicators.super_dumping
    ADD COLUMN IF NOT EXISTS trade_method_id SMALLINT REFERENCES public.ref_trade_methods(id);

ALTER TABLE indicators.minimal_dumping
    ADD COLUMN IF NOT EXISTS trade_method_id SMALLINT REFERENCES public.ref_trade_methods(id);

ALTER TABLE indicators.accelerated_payments
    ADD COLUMN IF NOT EXISTS trade_method_id SMALLINT REFERENCES public.ref_trade_methods(id);

ALTER TABLE indicators.contract_sum_increase
    ADD COLUMN IF NOT EXISTS trade_method_id SMALLINT REFERENCES public.ref_trade_methods(id);

ALTER TABLE indicators.contract_fragmentation
    ADD COLUMN IF NOT EXISTS trade_method_id SMALLINT REFERENCES public.ref_trade_methods(id);

-- Generic sync function for all indicator tables.
-- Each trigger passes its own table name via TG_TABLE_SCHEMA.TG_TABLE_NAME.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.sync_indicator_trade_method_id()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.fakt_trade_name IS NOT NULL AND NEW.fakt_trade_name <> '' THEN
        SELECT id INTO NEW.trade_method_id
        FROM public.ref_trade_methods
        WHERE name = NEW.fakt_trade_name;
    ELSE
        NEW.trade_method_id := NULL;
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER trg_super_dumping_sync_trade_method_id
    BEFORE INSERT OR UPDATE OF fakt_trade_name ON indicators.super_dumping
    FOR EACH ROW EXECUTE FUNCTION public.sync_indicator_trade_method_id();

CREATE TRIGGER trg_minimal_dumping_sync_trade_method_id
    BEFORE INSERT OR UPDATE OF fakt_trade_name ON indicators.minimal_dumping
    FOR EACH ROW EXECUTE FUNCTION public.sync_indicator_trade_method_id();

CREATE TRIGGER trg_accelerated_payments_sync_trade_method_id
    BEFORE INSERT OR UPDATE OF fakt_trade_name ON indicators.accelerated_payments
    FOR EACH ROW EXECUTE FUNCTION public.sync_indicator_trade_method_id();

CREATE TRIGGER trg_contract_sum_increase_sync_trade_method_id
    BEFORE INSERT OR UPDATE OF fakt_trade_name ON indicators.contract_sum_increase
    FOR EACH ROW EXECUTE FUNCTION public.sync_indicator_trade_method_id();

CREATE TRIGGER trg_contract_fragmentation_sync_trade_method_id
    BEFORE INSERT OR UPDATE OF fakt_trade_name ON indicators.contract_fragmentation
    FOR EACH ROW EXECUTE FUNCTION public.sync_indicator_trade_method_id();

-- Backfill existing rows for each indicator table.
UPDATE indicators.super_dumping sd
SET trade_method_id = tm.id
FROM public.ref_trade_methods tm
WHERE tm.name = sd.fakt_trade_name AND sd.trade_method_id IS NULL;

UPDATE indicators.minimal_dumping md
SET trade_method_id = tm.id
FROM public.ref_trade_methods tm
WHERE tm.name = md.fakt_trade_name AND md.trade_method_id IS NULL;

UPDATE indicators.accelerated_payments ap
SET trade_method_id = tm.id
FROM public.ref_trade_methods tm
WHERE tm.name = ap.fakt_trade_name AND ap.trade_method_id IS NULL;

UPDATE indicators.contract_sum_increase csi
SET trade_method_id = tm.id
FROM public.ref_trade_methods tm
WHERE tm.name = csi.fakt_trade_name AND csi.trade_method_id IS NULL;

UPDATE indicators.contract_fragmentation cf
SET trade_method_id = tm.id
FROM public.ref_trade_methods tm
WHERE tm.name = cf.fakt_trade_name AND cf.trade_method_id IS NULL;

-- Indexes on trade_method_id for each indicator table (replaces text-based filtering).
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_super_dumping_trade_method_id
    ON indicators.super_dumping (trade_method_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_trade_method_id
    ON indicators.minimal_dumping (trade_method_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_accelerated_payments_trade_method_id
    ON indicators.accelerated_payments (trade_method_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_sum_increase_trade_method_id
    ON indicators.contract_sum_increase (trade_method_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_fragmentation_trade_method_id
    ON indicators.contract_fragmentation (trade_method_id);

-- +goose Down
-- +goose NO TRANSACTION

DROP TRIGGER IF EXISTS trg_super_dumping_sync_trade_method_id ON indicators.super_dumping;
DROP TRIGGER IF EXISTS trg_minimal_dumping_sync_trade_method_id ON indicators.minimal_dumping;
DROP TRIGGER IF EXISTS trg_accelerated_payments_sync_trade_method_id ON indicators.accelerated_payments;
DROP TRIGGER IF EXISTS trg_contract_sum_increase_sync_trade_method_id ON indicators.contract_sum_increase;
DROP TRIGGER IF EXISTS trg_contract_fragmentation_sync_trade_method_id ON indicators.contract_fragmentation;
DROP FUNCTION IF EXISTS public.sync_indicator_trade_method_id();

DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_super_dumping_trade_method_id;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_minimal_dumping_trade_method_id;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_accelerated_payments_trade_method_id;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_sum_increase_trade_method_id;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_fragmentation_trade_method_id;

ALTER TABLE indicators.super_dumping DROP COLUMN IF EXISTS trade_method_id;
ALTER TABLE indicators.minimal_dumping DROP COLUMN IF EXISTS trade_method_id;
ALTER TABLE indicators.accelerated_payments DROP COLUMN IF EXISTS trade_method_id;
ALTER TABLE indicators.contract_sum_increase DROP COLUMN IF EXISTS trade_method_id;
ALTER TABLE indicators.contract_fragmentation DROP COLUMN IF EXISTS trade_method_id;
