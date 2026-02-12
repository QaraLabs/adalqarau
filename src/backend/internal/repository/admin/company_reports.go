package admin

import (
	"context"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type CompanyReport struct {
	ID              int64
	Bin             string
	ReportDate      time.Time
	RegionsScope    string
	IndicatorsScope string
	Bucket          string
	ObjectKey       string
	CreatedBy       string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	IsDeleted       bool
}

type CompanyReportsFilter struct {
	Bin       string
	IsDeleted *bool
	Limit     int32
	Offset    int32
}

func (r *Repository) GetCompanyReports(
	ctx context.Context,
	filter CompanyReportsFilter,
) ([]CompanyReport, error) {
	const op = "Repository.GetCompanyReports"

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.
		Select(
			"id",
			"bin",
			"report_date",
			"regions_scope",
			"indicators_scope",
			"bucket",
			"object_key",
			"created_by",
			"created_at",
			"updated_at",
			"is_deleted",
		).
		From("company_reports").
		OrderBy("created_at DESC")

	if filter.Bin != "" {
		query = query.Where(sq.ILike{"bin": "%" + filter.Bin + "%"})
	}

	if filter.IsDeleted != nil {
		query = query.Where(sq.Eq{"is_deleted": *filter.IsDeleted})
	}

	if filter.Limit > 0 {
		query = query.Limit(uint64(filter.Limit))
	}
	if filter.Offset > 0 {
		query = query.Offset(uint64(filter.Offset))
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: execute query: %w", op, err)
	}
	defer rows.Close()

	var reports []CompanyReport
	for rows.Next() {
		var report CompanyReport
		if scanErr := rows.Scan(
			&report.ID,
			&report.Bin,
			&report.ReportDate,
			&report.RegionsScope,
			&report.IndicatorsScope,
			&report.Bucket,
			&report.ObjectKey,
			&report.CreatedBy,
			&report.CreatedAt,
			&report.UpdatedAt,
			&report.IsDeleted,
		); scanErr != nil {
			return nil, fmt.Errorf("%s: scan row: %w", op, scanErr)
		}
		reports = append(reports, report)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("%s: iterate rows: %w", op, rowsErr)
	}

	return reports, nil
}

func (r *Repository) CountCompanyReports(
	ctx context.Context,
	filter CompanyReportsFilter,
) (int64, error) {
	const op = "Repository.CountCompanyReports"

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.
		Select("COUNT(*)").
		From("company_reports")

	if filter.Bin != "" {
		query = query.Where(sq.ILike{"bin": "%" + filter.Bin + "%"})
	}

	if filter.IsDeleted != nil {
		query = query.Where(sq.Eq{"is_deleted": *filter.IsDeleted})
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: build query: %w", op, err)
	}

	var count int64
	if err = r.pool.QueryRow(ctx, sql, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("%s: execute query: %w", op, err)
	}

	return count, nil
}

func (r *Repository) GetCompanyReportByID(
	ctx context.Context,
	reportID int64,
) (*CompanyReport, error) {
	const op = "Repository.GetCompanyReportByID"

	const query = `
		SELECT id, bin, report_date, regions_scope, indicators_scope,
		       bucket, object_key, created_by, created_at, updated_at, is_deleted
		FROM company_reports
		WHERE id = $1
		LIMIT 1`

	var report CompanyReport
	if err := r.pool.QueryRow(ctx, query, reportID).Scan(
		&report.ID,
		&report.Bin,
		&report.ReportDate,
		&report.RegionsScope,
		&report.IndicatorsScope,
		&report.Bucket,
		&report.ObjectKey,
		&report.CreatedBy,
		&report.CreatedAt,
		&report.UpdatedAt,
		&report.IsDeleted,
	); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &report, nil
}

func (r *Repository) MarkCompanyReportDeleted(
	ctx context.Context,
	reportID int64,
) error {
	const op = "Repository.MarkCompanyReportDeleted"

	const query = `
		UPDATE company_reports
		SET is_deleted = TRUE,
		    updated_at = NOW()
		WHERE id = $1
		RETURNING id`

	var returnedID int64
	if err := r.pool.QueryRow(ctx, query, reportID).Scan(&returnedID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
