CREATE TABLE IF NOT EXISTS anomalous_prices_generations
(
    generation_id UUID,
    source_sha256 FixedString(64),
    id Int64,
    contract_id Int64,
    contract_plan_id Int64,
    year Int32,
    month UInt8,
    region_id Int32,
    customer_bin String,
    supplier_bin String,
    customer_name String,
    supplier_name String,
    trade_method_name String,
    ref_enstru_code String,
    ref_enstru_name Nullable(String),
    ref_units_code String,
    actual_price Decimal(38, 9),
    compared_price Nullable(Decimal(38, 9)),
    enstru_median_price Nullable(Decimal(38, 9)),
    enstru_deviation_pct Nullable(Decimal(38, 9)),
    goszakup_median_price Nullable(Decimal(38, 9)),
    goszakup_deviation_pct Nullable(Decimal(38, 9)),
    compared_unit_code String,
    compared_to_source Nullable(String),
    compared_to Nullable(String),
    deviation_sort_is_null UInt8 MATERIALIZED isNull(multiIf(
        compared_to_source = 'goszakup', goszakup_deviation_pct,
        compared_to_source = 'enstru', enstru_deviation_pct,
        coalesce(goszakup_deviation_pct, enstru_deviation_pct)
    )),
    deviation_sort Decimal(38, 9) MATERIALIZED -coalesce(multiIf(
        compared_to_source = 'goszakup', goszakup_deviation_pct,
        compared_to_source = 'enstru', enstru_deviation_pct,
        coalesce(goszakup_deviation_pct, enstru_deviation_pct)
    ), toDecimal128(0, 9))
)
ENGINE = MergeTree
PARTITION BY (generation_id, year)
ORDER BY (generation_id, region_id, year, ref_enstru_code, id);

ALTER TABLE anomalous_prices_generations
    ADD COLUMN IF NOT EXISTS source_sha256 FixedString(64) AFTER generation_id;

ALTER TABLE anomalous_prices_generations
    ADD COLUMN IF NOT EXISTS deviation_sort_is_null UInt8 MATERIALIZED isNull(multiIf(
        compared_to_source = 'goszakup', goszakup_deviation_pct,
        compared_to_source = 'enstru', enstru_deviation_pct,
        coalesce(goszakup_deviation_pct, enstru_deviation_pct)
    ));

ALTER TABLE anomalous_prices_generations
    ADD COLUMN IF NOT EXISTS deviation_sort Decimal(38, 9) MATERIALIZED -coalesce(multiIf(
        compared_to_source = 'goszakup', goszakup_deviation_pct,
        compared_to_source = 'enstru', enstru_deviation_pct,
        coalesce(goszakup_deviation_pct, enstru_deviation_pct)
    ), toDecimal128(0, 9));

ALTER TABLE anomalous_prices_generations
    ADD PROJECTION IF NOT EXISTS anomalous_prices_by_deviation
    (
        SELECT *
        ORDER BY (generation_id, deviation_sort_is_null, deviation_sort, id)
    );

CREATE TABLE IF NOT EXISTS generation_partitions
(
    generation_id UUID,
    module LowCardinality(String),
    table_name LowCardinality(String),
    partition_key String,
    row_count UInt64,
    content_hash FixedString(64),
    source_sha256 FixedString(64),
    loaded_at DateTime64(6, 'UTC')
)
ENGINE = ReplacingMergeTree(loaded_at)
ORDER BY (module, generation_id, table_name, partition_key);
