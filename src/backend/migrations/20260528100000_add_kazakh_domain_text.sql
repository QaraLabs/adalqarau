-- +goose Up
ALTER TABLE public.company
    ADD COLUMN IF NOT EXISTS name_kk TEXT,
    ADD COLUMN IF NOT EXISTS full_name_kk TEXT;

ALTER TABLE public.contract_plans
    ADD COLUMN IF NOT EXISTS desc_kk TEXT,
    ADD COLUMN IF NOT EXISTS extra_desc_kk TEXT;

ALTER TABLE public.contracts
    ADD COLUMN IF NOT EXISTS fakt_trade_name_kk TEXT NOT NULL DEFAULT '';

ALTER TABLE public.ref_trade_methods
    ADD COLUMN IF NOT EXISTS name_kk TEXT;

UPDATE public.ref_trade_methods tm
SET name_kk = c.fakt_trade_name_kk
FROM (
    SELECT DISTINCT fakt_trade_name, fakt_trade_name_kk
    FROM public.contracts
    WHERE fakt_trade_name <> ''
      AND fakt_trade_name_kk <> ''
) c
WHERE tm.name = c.fakt_trade_name
  AND COALESCE(tm.name_kk, '') = '';

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.sync_contracts_trade_method_id()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.fakt_trade_name IS NOT NULL AND NEW.fakt_trade_name <> '' THEN
        INSERT INTO public.ref_trade_methods (name, name_kk)
        VALUES (NEW.fakt_trade_name, NULLIF(NEW.fakt_trade_name_kk, ''))
        ON CONFLICT (name) DO UPDATE SET
            name_kk = COALESCE(NULLIF(EXCLUDED.name_kk, ''), ref_trade_methods.name_kk);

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

DROP TRIGGER IF EXISTS trg_contracts_sync_trade_method_id ON public.contracts;
CREATE TRIGGER trg_contracts_sync_trade_method_id
    BEFORE INSERT OR UPDATE OF fakt_trade_name, fakt_trade_name_kk ON public.contracts
    FOR EACH ROW EXECUTE FUNCTION public.sync_contracts_trade_method_id();

-- +goose Down
ALTER TABLE public.ref_trade_methods
    DROP COLUMN IF EXISTS name_kk;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.sync_contracts_trade_method_id()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.fakt_trade_name IS NOT NULL AND NEW.fakt_trade_name <> '' THEN
        INSERT INTO public.ref_trade_methods (name)
        VALUES (NEW.fakt_trade_name)
        ON CONFLICT (name) DO NOTHING;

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

DROP TRIGGER IF EXISTS trg_contracts_sync_trade_method_id ON public.contracts;
CREATE TRIGGER trg_contracts_sync_trade_method_id
    BEFORE INSERT OR UPDATE OF fakt_trade_name ON public.contracts
    FOR EACH ROW EXECUTE FUNCTION public.sync_contracts_trade_method_id();

ALTER TABLE public.contracts
    DROP COLUMN IF EXISTS fakt_trade_name_kk;

ALTER TABLE public.contract_plans
    DROP COLUMN IF EXISTS extra_desc_kk,
    DROP COLUMN IF EXISTS desc_kk;

ALTER TABLE public.company
    DROP COLUMN IF EXISTS full_name_kk,
    DROP COLUMN IF EXISTS name_kk;
