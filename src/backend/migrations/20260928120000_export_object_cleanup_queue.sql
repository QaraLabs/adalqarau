-- +goose Up
CREATE TABLE IF NOT EXISTS export_object_cleanup_queue (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    bucket TEXT NOT NULL,
    object_key TEXT NOT NULL,
    UNIQUE (bucket, object_key)
);

-- +goose Down
-- Forward-only: queued object deletions must survive application rollback.
