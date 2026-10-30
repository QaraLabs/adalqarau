-- Datasets the source only offers as a whole, so a row it stops returning has
-- been removed. Rows carry the generation (one synchronization) that stored
-- them, and a generation counts once its row exists here: pages are written
-- first, so an interrupted synchronization changes nothing. Like the other
-- landing tables these are append-only.
CREATE TABLE rnu_generations (
    generation Int64,
    completed_at DateTime64(3, 'UTC')
) ENGINE = ReplacingMergeTree(completed_at)
ORDER BY generation;

CREATE TABLE rnu_entry_snapshots (
    generation Int64,
    source_entry_id String,
    ingested_at DateTime64(3, 'UTC'),
    rnu_id Int64,
    supplier_bin String,
    supplier_name_ru String,
    supplier_name_kk String,
    reason_id Int64,
    source_system_id Int64,
    start_date Nullable(DateTime('UTC')),
    end_date Nullable(DateTime('UTC')),
    index_date Nullable(DateTime('UTC'))
) ENGINE = ReplacingMergeTree(ingested_at)
ORDER BY (generation, source_entry_id);

-- A generation of tenders covers publication dates from window_start on. It
-- says nothing about tenders published earlier.
CREATE TABLE active_tender_generations (
    generation Int64,
    window_start DateTime64(3, 'UTC'),
    completed_at DateTime64(3, 'UTC')
) ENGINE = ReplacingMergeTree(completed_at)
ORDER BY generation;

CREATE TABLE active_tender_snapshots (
    generation Int64,
    id Int64,
    ingested_at DateTime64(3, 'UTC'),
    number String,
    name_ru String,
    name_kk String,
    customer_bin String,
    customer_name_ru String,
    customer_name_kk String,
    customer_region_id Int32,
    published_at DateTime64(3, 'UTC'),
    application_deadline DateTime64(3, 'UTC'),
    status_id Int32,
    status_ru String,
    status_kk String,
    total_sum Decimal(18, 2)
) ENGINE = ReplacingMergeTree(ingested_at)
ORDER BY (generation, id);

-- ordinal is the item's position in its tender, which tells apart items the
-- source repeats.
CREATE TABLE active_tender_item_snapshots (
    generation Int64,
    tender_id Int64,
    ordinal UInt32,
    ingested_at DateTime64(3, 'UTC'),
    id Int64,
    lot_id Int64,
    name_ru String,
    name_kk String,
    enstru_code String,
    unit_code String,
    quantity Float64,
    amount Decimal(18, 2)
) ENGINE = ReplacingMergeTree(ingested_at)
ORDER BY (generation, tender_id, ordinal);
