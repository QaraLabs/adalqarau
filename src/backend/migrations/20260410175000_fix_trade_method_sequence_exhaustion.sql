-- +goose Up
-- +goose StatementBegin

CREATE OR REPLACE FUNCTION public.sync_contracts_trade_method_id()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.fakt_trade_name IS NULL OR NEW.fakt_trade_name = '' THEN
        NEW.trade_method_id := NULL;
        RETURN NEW;
    END IF;

    SELECT id INTO NEW.trade_method_id
    FROM public.ref_trade_methods
    WHERE name = NEW.fakt_trade_name;

    IF NEW.trade_method_id IS NULL THEN
        BEGIN
            INSERT INTO public.ref_trade_methods (name)
            VALUES (NEW.fakt_trade_name)
            RETURNING id INTO NEW.trade_method_id;
        EXCEPTION
            WHEN unique_violation THEN
                SELECT id INTO NEW.trade_method_id
                FROM public.ref_trade_methods
                WHERE name = NEW.fakt_trade_name;
        END;
    END IF;

    RETURN NEW;
END;
$$;

-- +goose StatementEnd

SELECT setval(
    'public.ref_trade_methods_id_seq',
    GREATEST((SELECT COALESCE(MAX(id), 0) + 1 FROM public.ref_trade_methods), 1),
    false
);

-- +goose Down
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
