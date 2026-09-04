-- +goose Up
ALTER TABLE tender_participant_sync_queue
ADD COLUMN source_updated_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE tender_participant_sync_queue
DROP COLUMN source_updated_at;
