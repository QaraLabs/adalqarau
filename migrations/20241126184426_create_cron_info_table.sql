-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS cron_info (
  id SERIAL PRIMARY KEY,
  entity_type TEXT NOT NULL UNIQUE,
  last_processed_id BIGINT
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_cron_info_entity_type ON cron_info(entity_type);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_cron_info_entity_type;
DROP TABLE IF EXISTS cron_info;
-- +goose StatementEnd
