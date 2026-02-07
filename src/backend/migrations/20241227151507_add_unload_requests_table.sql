-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS unload_requests (
        id SERIAL PRIMARY KEY,
        priority INTEGER NOT NULL,
        request JSONB NOT NULL,
        status INTEGER NOT NULL,
        indicator INT NOT NULL,
        url TEXT NOT NULL,
        author TEXT NOT NULL,
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
--
-- DROP TABLE IF EXISTS unload_requests;
--
-- +goose StatementEnd
