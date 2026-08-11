-- +goose Up
ALTER TABLE indicators.shared_supplier_contacts
    DROP CONSTRAINT IF EXISTS shared_supplier_contacts_contact_type_check;
ALTER TABLE indicators.shared_supplier_contacts
    ADD CONSTRAINT shared_supplier_contacts_contact_type_check
    CHECK (contact_type IN ('email', 'phone', 'domain', 'address'));

ALTER TABLE indicators.multi_supplier_fragmentation
    ADD COLUMN IF NOT EXISTS ref_units_code TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE indicators.multi_supplier_fragmentation
    DROP COLUMN IF EXISTS ref_units_code;

ALTER TABLE indicators.shared_supplier_contacts
    DROP CONSTRAINT IF EXISTS shared_supplier_contacts_contact_type_check;
ALTER TABLE indicators.shared_supplier_contacts
    ADD CONSTRAINT shared_supplier_contacts_contact_type_check
    CHECK (contact_type IN ('email', 'phone'));
