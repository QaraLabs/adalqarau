-- +goose NO TRANSACTION
-- +goose Up
-- Retain plan IDs while allowing real lot IDs when OWS has no usable plans.
ALTER TABLE active_tender_items
    ADD COLUMN IF NOT EXISTS lot_id bigint NOT NULL DEFAULT 0;

-- Remove an unfinished concurrent build before retrying this migration.
DROP INDEX CONCURRENTLY IF EXISTS active_tender_items_identity_idx;
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS active_tender_items_identity_idx
    ON active_tender_items (tender_id, id, lot_id);

ALTER TABLE active_tender_items
    DROP CONSTRAINT IF EXISTS active_tender_items_pkey,
    ADD CONSTRAINT active_tender_items_pkey PRIMARY KEY USING INDEX active_tender_items_identity_idx;
