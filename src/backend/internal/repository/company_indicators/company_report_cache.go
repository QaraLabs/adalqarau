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
) (string, string, time.Time, error) {
	const op = "company_indicators.Repository.GetDailyCompanyReport"

	query := `
		SELECT bucket, object_key, created_at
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
		createdAt time.Time
	)

	err := r.pool.QueryRow(
		ctx,
		query,
		bin,
		reportDate,
		regionsScope,
		indicatorsScope,
	).Scan(&bucket, &objectKey, &createdAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", time.Time{}, nil
	}
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("%s: query daily company report: %w", op, err)
	}

	return bucket, objectKey, createdAt, nil
}

// UserReport represents a single company report row belonging to a user.
type UserReport struct {
	ID              int64
	BIN             string
	ReportDate      time.Time
	IndicatorsScope string
	Bucket          string
	ObjectKey       string
	CreatedAt       time.Time
}

func (r *Repository) ListUserReports(
	ctx context.Context,
	createdBy string,
) ([]UserReport, error) {
	const op = "company_indicators.Repository.ListUserReports"

	query := `
		SELECT id, bin, report_date, indicators_scope, bucket, object_key, created_at
		FROM company_reports
		WHERE created_by = $1
		  AND is_deleted = FALSE
		ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query, createdBy)
	if err != nil {
		return nil, fmt.Errorf("%s: query user reports: %w", op, err)
	}
	defer rows.Close()

	var reports []UserReport
	for rows.Next() {
		var report UserReport
		if scanErr := rows.Scan(
			&report.ID,
			&report.BIN,
			&report.ReportDate,
			&report.IndicatorsScope,
			&report.Bucket,
			&report.ObjectKey,
			&report.CreatedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("%s: scan user report row: %w", op, scanErr)
		}

		reports = append(reports, report)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("%s: iterate user report rows: %w", op, rowsErr)
	}

	return reports, nil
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
