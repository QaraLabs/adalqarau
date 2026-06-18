-- +goose Up
UPDATE service_config
SET value = '100',
    updated_at = CURRENT_TIMESTAMP
WHERE key IN ('fetch_contracts_batch_size', 'save_contracts_batch_size')
  AND value::int < 100;

-- +goose Down
UPDATE service_config
SET value = '30',
    updated_at = CURRENT_TIMESTAMP
WHERE key IN ('fetch_contracts_batch_size', 'save_contracts_batch_size')
  AND value = '100';
