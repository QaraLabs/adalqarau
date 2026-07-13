-- +goose Up
SET lock_timeout = '5s';
SET statement_timeout = '5min';

DELETE FROM public.indicator_access_flags
WHERE indicator = 'pre_payment_sum_multiplier';

DELETE FROM public.service_config
WHERE key IN (
    'pre_payment_sum_multiplier_growth_threshold',
    'pre_payment_sum_multiplier_payment_days'
);

DELETE FROM public.indicator_response_cache
WHERE indicator = 'pre_payment_sum_multiplier';

DROP TABLE IF EXISTS indicators.pre_payment_sum_multiplier;

-- +goose Down
SELECT 1;
