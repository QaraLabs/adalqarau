-- +goose Up
ALTER TABLE analytics_company_indicator_counts
    ADD COLUMN IF NOT EXISTS seasonal_year_end_spike INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS duplicate_plan_costs INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS unit_quantity_anomalies INT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE analytics_company_indicator_counts
    DROP COLUMN IF EXISTS unit_quantity_anomalies,
    DROP COLUMN IF EXISTS duplicate_plan_costs,
    DROP COLUMN IF EXISTS seasonal_year_end_spike;
