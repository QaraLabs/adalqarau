-- +goose Up
-- +goose StatementBegin

-- Drop obsolete all-time partnership tables (only _years tables are used)
DROP TABLE IF EXISTS partnerships.partnership_intensity CASCADE;
DROP TABLE IF EXISTS partnerships.joint_bidders_2 CASCADE;
DROP TABLE IF EXISTS partnerships.joint_bidders_3 CASCADE;

-- Drop joint_bidders_4 tables (feature not needed)
DROP TABLE IF EXISTS partnerships.joint_bidders_4 CASCADE;
DROP TABLE IF EXISTS partnerships.joint_bidders_4_years CASCADE;

-- Drop unused analytics tables (code not implemented)
DROP TABLE IF EXISTS analytics_high_risk_cobidders CASCADE;
DROP TABLE IF EXISTS analytics_refresh_log CASCADE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Tables are dropped permanently, recreate from original migrations if needed
-- +goose StatementEnd
