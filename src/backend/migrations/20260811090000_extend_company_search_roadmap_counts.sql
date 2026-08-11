-- +goose Up
ALTER TABLE analytics_company_indicator_counts
	ADD COLUMN IF NOT EXISTS direct_award_concentration INT NOT NULL DEFAULT 0,
	ADD COLUMN IF NOT EXISTS repeated_need INT NOT NULL DEFAULT 0,
	ADD COLUMN IF NOT EXISTS multi_supplier_fragmentation INT NOT NULL DEFAULT 0,
	ADD COLUMN IF NOT EXISTS payment_without_act INT NOT NULL DEFAULT 0,
	ADD COLUMN IF NOT EXISTS shared_supplier_contacts INT NOT NULL DEFAULT 0,
	ADD COLUMN IF NOT EXISTS anomalous_prepayment INT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE analytics_company_indicator_counts
	DROP COLUMN IF EXISTS anomalous_prepayment,
	DROP COLUMN IF EXISTS shared_supplier_contacts,
	DROP COLUMN IF EXISTS payment_without_act,
	DROP COLUMN IF EXISTS multi_supplier_fragmentation,
	DROP COLUMN IF EXISTS repeated_need,
	DROP COLUMN IF EXISTS direct_award_concentration;
