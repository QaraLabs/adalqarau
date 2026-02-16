-- +goose Up
-- Reset all yearly contract sync times to re-sync missing contracts.
-- Years 2023 and 2024 have significant gaps (~300-700K missing contracts).
-- All years are reset to ensure complete data coverage.
UPDATE cron_info
SET last_sync_time = MAKE_TIMESTAMP(
    CAST(REPLACE(entity_type, 'contract_', '') AS INT), 1, 1, 0, 0, 0
)
WHERE entity_type LIKE 'contract_%'
  AND entity_type ~ '^contract_[0-9]{4}$';

-- +goose Down
-- No rollback needed — sync will naturally progress forward.
