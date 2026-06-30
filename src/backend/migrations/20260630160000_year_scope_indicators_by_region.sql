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

ALTER TABLE analytics_indicators_by_region
    ADD CONSTRAINT analytics_indicators_by_region_region_id_indicator_fin_year_key
    UNIQUE (region_id, indicator, fin_year);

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
