-- +goose Up
DROP TABLE IF EXISTS public.indicator_response_cache;

-- +goose Down
-- Forward-only cleanup. Restore the table from a pre-migration backup if needed.
