package companyindicators

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/google/uuid"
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

	runID, err := e2eRunID(ctx)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("%s: %w", op, err)
	}
	if runID.Valid {
		report, queryErr := r.queries.GetDailyE2ECompanyReport(
			ctx,
			db.GetDailyE2ECompanyReportParams{
				RunID:           runID,
				Bin:             bin,
				ReportDate:      pgtype.Date{Time: reportDate, Valid: true},
				RegionsScope:    regionsScope,
				IndicatorsScope: indicatorsScope,
			},
		)
		if errors.Is(queryErr, pgx.ErrNoRows) {
			return "", "", time.Time{}, nil
		}
		if queryErr != nil {
			return "", "", time.Time{}, fmt.Errorf("%s: query e2e daily company report: %w", op, queryErr)
		}
		return report.Bucket, report.ObjectKey, report.CreatedAt.Time, nil
	}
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

	rows, err := r.queries.ListUserCompanyReports(ctx, createdBy)
	if err != nil {
		return nil, fmt.Errorf("%s: query user reports: %w", op, err)
	}

	reports := make([]UserReport, 0, len(rows))
	for _, row := range rows {
		reports = append(reports, UserReport{
			ID:              row.ID,
			BIN:             row.Bin,
			ReportDate:      row.ReportDate.Time,
			IndicatorsScope: row.IndicatorsScope,
			Bucket:          row.Bucket,
			ObjectKey:       row.ObjectKey,
			CreatedAt:       row.CreatedAt.Time,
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

	runID, err := e2eRunID(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if runID.Valid {
		rows, upsertErr := r.queries.UpsertDailyE2ECompanyReport(
			ctx,
			db.UpsertDailyE2ECompanyReportParams{
				RunID:           runID,
				Bin:             bin,
				ReportDate:      pgtype.Date{Time: reportDate, Valid: true},
				RegionsScope:    regionsScope,
				IndicatorsScope: indicatorsScope,
				Bucket:          bucket,
				ObjectKey:       objectKey,
				CreatedBy:       createdBy,
			},
		)
		if upsertErr != nil {
			return fmt.Errorf("%s: upsert e2e daily company report: %w", op, upsertErr)
		}
		if rows != 1 {
			return fmt.Errorf("%s: e2e run is no longer active", op)
		}
		return nil
	}
	err = r.queries.UpsertDailyCompanyReport(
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

func (r *Repository) TrackE2EObject(ctx context.Context, bucket, objectKey string) error {
	if !context_info.IsE2E(ctx) {
		return nil
	}
	runID, err := e2eRunID(ctx)
	if err != nil {
		return fmt.Errorf("track e2e company report: %w", err)
	}
	rows, err := r.queries.TrackE2ETestObject(ctx, db.TrackE2ETestObjectParams{
		RunID:        runID,
		Bucket:       bucket,
		ObjectKey:    objectKey,
		ResourceKind: "company_report",
	})
	if err != nil {
		return fmt.Errorf("track e2e company report: %w", err)
	}
	if rows != 1 {
		return fmt.Errorf("track e2e company report: run is no longer active")
	}
	return nil
}

func (r *Repository) MarkE2EObjectUploaded(ctx context.Context, bucket, objectKey string) error {
	runID, err := e2eRunID(ctx)
	if err != nil {
		return fmt.Errorf("finalize e2e company report: %w", err)
	}
	if !runID.Valid {
		return nil
	}
	rows, err := r.queries.MarkE2ETestObjectUploaded(
		ctx,
		db.MarkE2ETestObjectUploadedParams{RunID: runID, Bucket: bucket, ObjectKey: objectKey},
	)
	if err != nil {
		return fmt.Errorf("finalize e2e company report: %w", err)
	}
	if rows != 1 {
		return fmt.Errorf("finalize e2e company report: reservation is missing")
	}
	return nil
}

func e2eRunID(ctx context.Context) (pgtype.UUID, error) {
	if !context_info.IsE2E(ctx) {
		return pgtype.UUID{}, nil
	}
	parsed, err := uuid.Parse(context_info.E2ERunID(ctx))
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("invalid e2e run ID")
	}
	return pgtype.UUID{Bytes: [16]byte(parsed), Valid: true}, nil
}
