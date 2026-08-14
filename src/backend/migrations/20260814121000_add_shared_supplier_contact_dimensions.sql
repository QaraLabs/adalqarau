-- +goose Up
SET LOCAL statement_timeout = '9min';

ALTER TABLE indicators.shared_supplier_contacts
    ADD COLUMN supplier_bins TEXT[] NOT NULL DEFAULT '{}';

UPDATE indicators.shared_supplier_contacts s
SET supplier_bins = ARRAY(
    SELECT DISTINCT supplier_bin
    FROM unnest(ARRAY[s.supplier_bin] || ARRAY(
        SELECT jsonb_array_elements_text(s.related_supplier_bins)
    )) supplier_bin
    WHERE supplier_bin <> ''
);

CREATE TABLE IF NOT EXISTS indicators.shared_supplier_contact_dimensions (
    signal_id BIGINT NOT NULL REFERENCES indicators.shared_supplier_contacts (id) ON DELETE CASCADE,
    year INTEGER NOT NULL CHECK (year > 0),
    region_id INTEGER NOT NULL CHECK (region_id > 0),
    method_month_pairs JSONB NOT NULL CHECK (jsonb_typeof(method_month_pairs) = 'array'),
    PRIMARY KEY (signal_id, year, region_id)
);

CREATE INDEX IF NOT EXISTS idx_shared_supplier_contact_dimensions_region_year_signal
    ON indicators.shared_supplier_contact_dimensions (region_id, year, signal_id);

INSERT INTO indicators.shared_supplier_contact_dimensions (
    signal_id,
    year,
    region_id,
    method_month_pairs
)
WITH signal_suppliers AS MATERIALIZED (
    SELECT s.id AS signal_id, group_suppliers.supplier_bin
    FROM indicators.shared_supplier_contacts s
    CROSS JOIN LATERAL UNNEST(s.supplier_bins) group_suppliers(supplier_bin)
    WHERE s.hidden = false
), unique_supplier_bins AS MATERIALIZED (
    SELECT DISTINCT supplier_bin
    FROM signal_suppliers
), supplier_dimensions AS MATERIALIZED (
    SELECT DISTINCT
        c.supplier_bin,
        c.fin_year AS year,
        c.region_id,
        jsonb_build_array(
            c.fakt_trade_name,
            COALESCE(EXTRACT(MONTH FROM c.crdate)::integer, 0)
        ) AS method_month_pair
    FROM contracts c
    INNER JOIN unique_supplier_bins suppliers USING (supplier_bin)
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.fin_year > 0
        AND c.region_id > 0
)
SELECT
    signal_suppliers.signal_id,
    supplier_dimensions.year,
    supplier_dimensions.region_id,
    jsonb_agg(
        DISTINCT supplier_dimensions.method_month_pair
        ORDER BY supplier_dimensions.method_month_pair
    ) AS method_month_pairs
FROM signal_suppliers
INNER JOIN supplier_dimensions USING (supplier_bin)
GROUP BY signal_suppliers.signal_id, supplier_dimensions.year, supplier_dimensions.region_id
ON CONFLICT DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS indicators.shared_supplier_contact_dimensions;
ALTER TABLE indicators.shared_supplier_contacts DROP COLUMN supplier_bins;
