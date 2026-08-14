-- +goose Up
ALTER TABLE indicators.repeated_need
    ADD COLUMN region_id INTEGER,
    ADD COLUMN supplier_bins TEXT[] NOT NULL DEFAULT '{}';

UPDATE indicators.repeated_need r
SET region_id = COALESCE((
    SELECT c.region_id FROM contracts c WHERE c.id = r.anchor_contract_id
), 0),
supplier_bins = ARRAY(
    SELECT DISTINCT supplier_bin
    FROM jsonb_array_elements_text(COALESCE(r.evidence->'suppliers', '[]'::jsonb)) supplier_bin
    WHERE supplier_bin <> ''
);

ALTER TABLE indicators.repeated_need
    ALTER COLUMN region_id SET DEFAULT 0,
    ALTER COLUMN region_id SET NOT NULL;

CREATE INDEX idx_repeated_need_year_region_id_desc
    ON indicators.repeated_need (year, region_id, id DESC)
    WHERE hidden = false;

-- +goose Down
DROP INDEX IF EXISTS indicators.idx_repeated_need_year_region_id_desc;
ALTER TABLE indicators.repeated_need DROP COLUMN region_id;
ALTER TABLE indicators.repeated_need DROP COLUMN supplier_bins;
