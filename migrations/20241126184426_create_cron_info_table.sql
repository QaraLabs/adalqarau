-- +goose Up
-- +goose NO TRANSACTION
CREATE TABLE
  IF NOT EXISTS cron_info (
    id SERIAL PRIMARY KEY,
    entity_type TEXT NOT NULL UNIQUE,
    last_processed_id BIGINT
  );

-- +goose Down
DROP TABLE IF EXISTS cron_info;
