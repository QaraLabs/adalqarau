-- +goose Up
ALTER TABLE analytics_partnership_by_trade_method
    ADD COLUMN IF NOT EXISTS trade_method_kk VARCHAR(200) NOT NULL DEFAULT '';

UPDATE analytics_partnership_by_trade_method ap
SET trade_method_kk = COALESCE(tm.name_kk, '')
FROM ref_trade_methods tm
WHERE ap.trade_method = tm.name
  AND ap.trade_method_kk = '';

-- +goose Down
ALTER TABLE analytics_partnership_by_trade_method
    DROP COLUMN IF EXISTS trade_method_kk;
