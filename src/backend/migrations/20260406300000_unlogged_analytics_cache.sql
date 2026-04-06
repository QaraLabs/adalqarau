-- +goose Up
ALTER TABLE analytics_company_indicator_counts SET UNLOGGED;

-- +goose Down
ALTER TABLE analytics_company_indicator_counts SET LOGGED;
