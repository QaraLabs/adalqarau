package company_indicators

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetDailyCompanyReport(
	ctx context.Context,
	bin string,
	reportDate time.Time,
	regionsScope string,
	indicatorsScope string,
) (string, string, error) {
	const op = "company_indicators.Repository.GetDailyCompanyReport"

	query := `
		SELECT bucket, object_key
		FROM company_reports
		WHERE bin = $1
		  AND report_date = $2
		  AND regions_scope = $3
		  AND indicators_scope = $4
		  AND is_deleted = FALSE
		LIMIT 1`

	var (
		bucket    string
		objectKey string
	)

	err := r.pool.QueryRow(
		ctx,
		query,
		bin,
		reportDate,
		regionsScope,
		indicatorsScope,
	).Scan(&bucket, &objectKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", nil
	}
	if err != nil {
		return "", "", fmt.Errorf("%s: query daily company report: %w", op, err)
	}

	return bucket, objectKey, nil
}

func (r *Repository) UpsertDailyCompanyReport(
	ctx context.Context,
	bin string,
	reportDate time.Time,
	regionsScope string,
	indicatorsScope string,
	bucket string,
	objectKey string,
	createdBy string,
) error {
	const op = "company_indicators.Repository.UpsertDailyCompanyReport"

	query := `
		INSERT INTO company_reports (
			bin,
			report_date,
			regions_scope,
			indicators_scope,
			bucket,
			object_key,
			is_deleted,
			created_by,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, FALSE, $7, NOW(), NOW())
		ON CONFLICT (bin, report_date, regions_scope, indicators_scope)
		DO UPDATE SET
			bucket = EXCLUDED.bucket,
			object_key = EXCLUDED.object_key,
			is_deleted = FALSE,
			created_by = EXCLUDED.created_by,
			updated_at = NOW()`

	_, err := r.pool.Exec(
		ctx,
		query,
		bin,
		reportDate,
		regionsScope,
		indicatorsScope,
		bucket,
		objectKey,
		createdBy,
	)
	if err != nil {
		return fmt.Errorf("%s: upsert daily company report: %w", op, err)
	}

	return nil
}
