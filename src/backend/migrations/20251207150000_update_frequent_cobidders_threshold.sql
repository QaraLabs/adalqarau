-- +goose Up
UPDATE service_config
SET value = '50'
WHERE key = 'frequent_cobidders_threshold';

-- +goose Down
UPDATE service_config
SET value = '70'
WHERE key = 'frequent_cobidders_threshold';
