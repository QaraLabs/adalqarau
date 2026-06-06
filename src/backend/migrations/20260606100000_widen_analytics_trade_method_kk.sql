-- +goose Up
ALTER TABLE analytics_partnership_by_trade_method
    ALTER COLUMN trade_method_kk TYPE TEXT;

-- +goose Down
SELECT 1;
