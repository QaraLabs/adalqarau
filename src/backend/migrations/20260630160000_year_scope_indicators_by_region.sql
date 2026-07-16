-- +goose Up
SET lock_timeout = '5s';
SET statement_timeout = '5min';

DELETE FROM analytics_indicators_by_region;

ALTER TABLE analytics_indicators_by_region
    DROP CONSTRAINT IF EXISTS analytics_indicators_by_region_region_id_indicator_key;

ALTER TABLE analytics_indicators_by_region
    ADD COLUMN IF NOT EXISTS fin_year INT NOT NULL DEFAULT 0;

ALTER TABLE analytics_indicators_by_region
    ALTER COLUMN fin_year DROP DEFAULT;

-- +goose StatementBegin
DO $$
DECLARE
    constraint_name CONSTANT TEXT := 'analytics_indicators_by_region_region_id_indicator_fin_year_key';
BEGIN
    IF EXISTS (
        SELECT 1
        FROM pg_catalog.pg_constraint c
        WHERE c.conrelid = 'public.analytics_indicators_by_region'::regclass
          AND c.conname = constraint_name
    ) THEN
        IF NOT EXISTS (
            SELECT 1
            FROM pg_catalog.pg_constraint c
            WHERE c.conrelid = 'public.analytics_indicators_by_region'::regclass
              AND c.conname = constraint_name
              AND c.contype = 'u'
              AND c.convalidated
              AND NOT c.condeferrable
              AND NOT c.condeferred
              AND c.conkey = ARRAY[
                  (
                      SELECT a.attnum
                      FROM pg_catalog.pg_attribute a
                      WHERE a.attrelid = c.conrelid
                        AND a.attname = 'region_id'
                        AND NOT a.attisdropped
                  ),
                  (
                      SELECT a.attnum
                      FROM pg_catalog.pg_attribute a
                      WHERE a.attrelid = c.conrelid
                        AND a.attname = 'indicator'
                        AND NOT a.attisdropped
                  ),
                  (
                      SELECT a.attnum
                      FROM pg_catalog.pg_attribute a
                      WHERE a.attrelid = c.conrelid
                        AND a.attname = 'fin_year'
                        AND NOT a.attisdropped
                  )
              ]::SMALLINT[]
        ) THEN
            RAISE EXCEPTION '% has an incompatible definition', constraint_name;
        END IF;
    ELSE
        ALTER TABLE public.analytics_indicators_by_region
            ADD CONSTRAINT analytics_indicators_by_region_region_id_indicator_fin_year_key
            UNIQUE (region_id, indicator, fin_year);
    END IF;
END
$$;
-- +goose StatementEnd

DELETE FROM indicator_response_cache
WHERE indicator IN ('visualization', 'home');

DELETE FROM cache
WHERE key LIKE 'daca:visualization:indicators_by_region:%';

-- +goose Down
DELETE FROM analytics_indicators_by_region;

ALTER TABLE analytics_indicators_by_region
    DROP CONSTRAINT IF EXISTS analytics_indicators_by_region_region_id_indicator_fin_year_key;

ALTER TABLE analytics_indicators_by_region
    DROP COLUMN IF EXISTS fin_year;

ALTER TABLE analytics_indicators_by_region
    ADD CONSTRAINT analytics_indicators_by_region_region_id_indicator_key
    UNIQUE (region_id, indicator);
