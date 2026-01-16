-- +goose Up
-- +goose StatementBegin

-- Drop analytics materialized views
DROP MATERIALIZED VIEW IF EXISTS mv_tender_competition_by_year CASCADE;
DROP MATERIALIZED VIEW IF EXISTS mv_partnership_by_trade_method CASCADE;
DROP MATERIALIZED VIEW IF EXISTS mv_market_stats_by_year CASCADE;
DROP MATERIALIZED VIEW IF EXISTS mv_indicators_by_year CASCADE;
DROP MATERIALIZED VIEW IF EXISTS mv_indicators_by_region CASCADE;
DROP MATERIALIZED VIEW IF EXISTS mv_tender_participant_distribution CASCADE;
DROP MATERIALIZED VIEW IF EXISTS mv_high_risk_cobidders_by_year CASCADE;

-- Drop analytics cache tables
DROP TABLE IF EXISTS analytics_cache CASCADE;
DROP TABLE IF EXISTS analytics_tender_competition CASCADE;
DROP TABLE IF EXISTS analytics_partnership CASCADE;
DROP TABLE IF EXISTS analytics_market_stats CASCADE;
DROP TABLE IF EXISTS analytics_indicators CASCADE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Analytics tables/views are removed permanently
-- They can be recreated from source data if needed
-- No rollback action required
-- +goose StatementEnd
