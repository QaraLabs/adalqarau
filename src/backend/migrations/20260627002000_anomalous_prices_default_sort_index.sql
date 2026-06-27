-- +goose Up
SET lock_timeout = '5s';
SET statement_timeout = '5min';

CREATE INDEX IF NOT EXISTS idx_anomalous_prices_year_status_deviation_desc
	ON indicators.anomalous_prices (
		year,
		status,
		(CASE compared_to_source
			WHEN 'goszakup' THEN goszakup_deviation_pct
			WHEN 'enstru' THEN enstru_deviation_pct
			ELSE COALESCE(goszakup_deviation_pct, enstru_deviation_pct)
		END) DESC NULLS LAST
	)
	WHERE hidden = false;

-- +goose Down
DROP INDEX IF EXISTS indicators.idx_anomalous_prices_year_status_deviation_desc;
