-- +goose Up
-- +goose StatementBegin
CREATE TABLE
  IF NOT EXISTS indicator_events (
    id SERIAL PRIMARY KEY,
    indicator INTEGER NOT NULL,
    indicator_id INTEGER NOT NULL,
    status INTEGER NOT NULL,
    login TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW (),
    reason TEXT
  );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS indicator_events;

-- +goose StatementEnd
