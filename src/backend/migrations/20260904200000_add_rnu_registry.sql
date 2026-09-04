-- +goose Up
-- Public organization-level RNU metadata mirrored from OWS v3. Personal,
-- banking, court and founder data are intentionally excluded.
CREATE TABLE rnu_entries (
    source_entry_id TEXT PRIMARY KEY,
    rnu_id BIGINT NOT NULL,
    supplier_bin TEXT NOT NULL,
    supplier_name_ru TEXT NOT NULL DEFAULT '',
    supplier_name_kk TEXT NOT NULL DEFAULT '',
    reason_id BIGINT NOT NULL DEFAULT 0,
    source_system_id BIGINT NOT NULL DEFAULT 0,
    start_date TIMESTAMPTZ,
    end_date TIMESTAMPTZ,
    index_date TIMESTAMPTZ,
    synced_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT rnu_entries_supplier_bin_format CHECK (supplier_bin ~ '^[0-9]{12}$')
);

CREATE INDEX rnu_entries_supplier_bin_idx
    ON rnu_entries (supplier_bin, end_date DESC NULLS FIRST, rnu_id DESC);
