package companyindicators

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) GetDailyCompanyReport(
	ctx context.Context,
	bin string,
	reportDate time.Time,
	regionsScope string,
	indicatorsScope string,
) (string, string, time.Time, error) {
	const op = "company_indicators.Repository.GetDailyCompanyReport"

	report, err := r.queries.GetDailyCompanyReport(ctx, db.GetDailyCompanyReportParams{
		Bin:             bin,
		ReportDate:      pgtype.Date{Time: reportDate, Valid: true},
		RegionsScope:    regionsScope,
		IndicatorsScope: indicatorsScope,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", time.Time{}, nil
	}
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("%s: query daily company report: %w", op, err)
	}

	return report.Bucket, report.ObjectKey, report.CreatedAt.Time, nil
}

func (r *Repository) ListUserReports(
	ctx context.Context,
	createdBy string,
) ([]company_indicators.UserReport, error) {
	const op = "company_indicators.Repository.ListUserReports"

	rows, err := r.queries.ListUserCompanyReports(ctx, createdBy)
	if err != nil {
		return nil, fmt.Errorf("%s: query user reports: %w", op, err)
	}

	reports := make([]company_indicators.UserReport, 0, len(rows))
	for _, row := range rows {
		var expiresAt *time.Time
		if row.ExpiresAt.Valid {
			value := row.ExpiresAt.Time
			expiresAt = &value
		}
		reports = append(reports, company_indicators.UserReport{
			ID:              row.ID,
			BIN:             row.Bin,
			ReportDate:      row.ReportDate.Time,
			IndicatorsScope: row.IndicatorsScope,
			RegionsScope:    row.RegionsScope,
			Bucket:          row.Bucket,
			ObjectKey:       row.ObjectKey,
			CreatedAt:       row.CreatedAt.Time,
			ExpiresAt:       expiresAt,
		})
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

	err := r.queries.UpsertDailyCompanyReport(
		ctx,
		db.UpsertDailyCompanyReportParams{
			Bin:             bin,
			ReportDate:      pgtype.Date{Time: reportDate, Valid: true},
			RegionsScope:    regionsScope,
			IndicatorsScope: indicatorsScope,
			Bucket:          bucket,
			ObjectKey:       objectKey,
			CreatedBy:       createdBy,
		},
	)
	if err != nil {
		return fmt.Errorf("%s: upsert daily company report: %w", op, err)
	}

	return nil
}

// AddCompanyReportRequester records access without changing the artifact's author or expiry.
func (r *Repository) AddCompanyReportRequester(ctx context.Context, bucket, objectKey, requestedBy string) error {
	rows, err := r.queries.AddCompanyReportRequester(ctx, db.AddCompanyReportRequesterParams{
		Bucket: bucket, ObjectKey: objectKey, RequestedBy: requestedBy,
	})
	if err != nil {
		return fmt.Errorf("record company report requester: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("record company report requester: %w", pgx.ErrNoRows)
	}
	return nil
}
