-- Reference prices: what the portal's price report says a unit of a catalogue
-- code cost in a year, summarized by the API from the report's records.
-- Like the other landing tables this one is append-only. The current price of
-- a (code, unit, year) is the most recently ingested one, and sending the
-- same price again collapses into the stored row.
--
-- median_price is not a tiyn amount. The API computes it in floating point
-- and PostgreSQL keeps the shortest decimal form of that value. Decimal(38, 19),
-- the type a PostgreSQL numeric arrives in, holds the same digits, so
-- thresholds are compared with exactly the value PostgreSQL has. 0 means the
-- report had no usable price.
CREATE TABLE reference_price_snapshots (
    ref_enstru_code String,
    ref_units_code LowCardinality(String),
    year UInt16,
    snapshot_hash UInt64,
    ingested_at DateTime64(3, 'UTC'),
    record_count UInt32,
    median_price Decimal(38, 19)
) ENGINE = ReplacingMergeTree(ingested_at)
ORDER BY (ref_enstru_code, ref_units_code, year, snapshot_hash);
