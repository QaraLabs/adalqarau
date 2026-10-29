CREATE OR REPLACE TABLE ${build}.partnership_by_trade_method
(
    trade_method LowCardinality(String),
    trade_method_kk LowCardinality(String),
    fin_year UInt16,
    pair_count UInt64
)
ENGINE = MergeTree
ORDER BY (trade_method, fin_year);
