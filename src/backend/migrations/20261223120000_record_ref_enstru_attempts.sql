-- When the prices of a catalogue code were last attempted, whatever came of it.
-- updated_at stays the date of the last collection. NULL: not attempted since
-- this migration.
-- +goose Up
ALTER TABLE ref_enstru_registry
    ADD COLUMN IF NOT EXISTS attempted_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE ref_enstru_registry
    DROP COLUMN IF EXISTS attempted_at;
