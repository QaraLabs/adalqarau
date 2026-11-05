package admin

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/pgconv"
)

type Store struct{ queries Queries }

func NewStore(queries Queries) *Store { return &Store{queries: queries} }

func repositoryPagination(limit int32, offset int64) (int32, error) {
	if limit < export.MinLimit {
		limit = export.DefaultLimit
	} else if limit > export.MaxLimit {
		limit = export.MaxLimit
	}
	if offset < 0 || offset > math.MaxInt32 {
		return 0, fmt.Errorf("pagination offset outside supported range: %d", offset)
	}
	return limit, nil
}

func (r *Store) GetCompanyReports(ctx context.Context, filter adminmodel.CompanyReportsFilter) ([]adminmodel.CompanyReport, int64, error) {
	limit, err := repositoryPagination(filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get company reports: %w", err)
	}
	params := db.GetAdminCompanyReportsParams{Bin: lo.EmptyableToPtr(filter.Bin), IsDeleted: filter.IsDeleted, LimitCount: limit, OffsetCount: filter.Offset}
	rows, err := r.queries.GetAdminCompanyReports(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("get company reports: list: %w", err)
	}
	total, err := r.queries.CountAdminCompanyReports(ctx, db.CountAdminCompanyReportsParams{Bin: params.Bin, IsDeleted: params.IsDeleted})
	if err != nil {
		return nil, 0, fmt.Errorf("get company reports: count: %w", err)
	}
	result := make([]adminmodel.CompanyReport, len(rows))
	for i, row := range rows {
		result[i] = companyReport(db.GetCompanyReportByIDRow(row))
	}
	return result, total, nil
}
func (r *Store) GetCompanyReportByID(ctx context.Context, id int64) (adminmodel.CompanyReport, error) {
	row, err := r.queries.GetCompanyReportByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return adminmodel.CompanyReport{}, adminmodel.ErrNotFound
	}
	if err != nil {
		return adminmodel.CompanyReport{}, fmt.Errorf("get company report by ID: %w", err)
	}
	return companyReport(row), nil
}

// companyReport maps the column list both company report reads select. The list
// query's row converts to this one, which stops compiling if the two drift.
func companyReport(row db.GetCompanyReportByIDRow) adminmodel.CompanyReport {
	return adminmodel.CompanyReport{ID: row.ID, Bin: row.Bin, ReportDate: row.ReportDate.Time, RegionsScope: row.RegionsScope, IndicatorsScope: row.IndicatorsScope, Bucket: row.Bucket, ObjectKey: row.ObjectKey, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time, IsDeleted: row.IsDeleted}
}

func (r *Store) DeleteCompanyReportByID(ctx context.Context, id int64, defaultBucket string) error {
	_, err := r.queries.DeleteAdminCompanyReportByID(ctx, db.DeleteAdminCompanyReportByIDParams{ID: id, DefaultBucket: defaultBucket})
	if errors.Is(err, pgx.ErrNoRows) {
		return adminmodel.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete company report by ID: %w", err)
	}
	return nil
}

func (r *Store) GetUnloads(ctx context.Context, filter adminmodel.UnloadsFilter) ([]adminmodel.Unload, int64, error) {
	limit, err := repositoryPagination(filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get unloads: %w", err)
	}
	author := lo.EmptyableToPtr(filter.Author)
	rows, err := r.queries.GetAdminUnloads(ctx, db.GetAdminUnloadsParams{Author: author, LimitCount: limit, OffsetCount: filter.Offset})
	if err != nil {
		return nil, 0, fmt.Errorf("get unloads: list: %w", err)
	}
	total, err := r.queries.CountAdminUnloads(ctx, author)
	if err != nil {
		return nil, 0, fmt.Errorf("get unloads: count: %w", err)
	}
	result := make([]adminmodel.Unload, len(rows))
	for i, row := range rows {
		u := adminmodel.Unload{ID: int64(row.ID), Author: row.Author, Status: row.Status, Indicator: row.Indicator, URL: row.Url, CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time, PublicationReconciliationFailed: row.PublicationReconciliationFailed != nil && *row.PublicationReconciliationFailed, PublicationAttempts: row.PublicationCleanupAttempts}
		if row.OutputBucket != nil {
			u.OutputBucket = *row.OutputBucket
		}
		if row.OutputKey != nil {
			u.OutputKey = *row.OutputKey
		}
		if row.PublicationBucket != nil && row.PublicationKey != nil {
			u.PublicationObjectID = publicationObjectID(*row.PublicationBucket, *row.PublicationKey)
		}
		u.PublicationNextRetryAt = pgconv.TimestamptzPtr(row.PublicationCleanupRetryNotBefore)
		result[i] = u
	}
	return result, total, nil
}
func (r *Store) GetUnloadByID(ctx context.Context, id int64) (adminmodel.Unload, error) {
	row, err := r.queries.GetAdminUnloadByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return adminmodel.Unload{}, adminmodel.ErrNotFound
	}
	if err != nil {
		return adminmodel.Unload{}, fmt.Errorf("get unload by ID: %w", err)
	}
	unload := adminmodel.Unload{ID: row.ID, URL: row.Url}
	if row.OutputBucket != nil {
		unload.OutputBucket = *row.OutputBucket
	}
	if row.OutputKey != nil {
		unload.OutputKey = *row.OutputKey
	}
	return unload, nil
}
func (r *Store) DeleteUnloadByID(ctx context.Context, id int64, defaultBucket string) error {
	_, err := r.queries.DeleteAdminUnloadByID(ctx, db.DeleteAdminUnloadByIDParams{ID: id, DefaultBucket: defaultBucket})
	if errors.Is(err, pgx.ErrNoRows) {
		return adminmodel.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete unload by ID: %w", err)
	}
	return nil
}
func (r *Store) DeleteAllExportsAndQueue(ctx context.Context, defaultBucket string) error {
	if _, err := r.queries.DeleteAllExportsAndQueue(ctx, defaultBucket); err != nil {
		return fmt.Errorf("delete all exports and queue: %w", err)
	}
	return nil
}
func (r *Store) ListQueuedExportObjects(ctx context.Context, batchSize int32) ([]adminmodel.StorageObject, error) {
	rows, err := r.queries.ListQueuedExportObjects(ctx, batchSize)
	if err != nil {
		return nil, fmt.Errorf("list queued export objects: %w", err)
	}
	objects := make([]adminmodel.StorageObject, len(rows))
	for i, row := range rows {
		objects[i] = adminmodel.StorageObject{ID: row.ID, Bucket: row.Bucket, Key: row.ObjectKey}
	}
	return objects, nil
}
func (r *Store) ClearQueuedExportObject(ctx context.Context, id int64) error {
	if _, err := r.queries.ClearQueuedExportObject(ctx, id); err != nil {
		return fmt.Errorf("clear queued export object: %w", err)
	}
	return nil
}

func (r *Store) ListIndicatorAccessFlags(ctx context.Context) ([]adminmodel.IndicatorAccessFlag, error) {
	rows, e := r.queries.ListIndicatorAccessFlags(ctx)
	if e != nil {
		return nil, fmt.Errorf("list indicator access flags: %w", e)
	}
	v := make([]adminmodel.IndicatorAccessFlag, len(rows))
	for i, row := range rows {
		v[i] = accessFlag(row)
	}
	return v, nil
}
func (r *Store) UpdateIndicatorAccessFlag(ctx context.Context, flag adminmodel.IndicatorAccessFlag, description string) (adminmodel.IndicatorAccessFlag, error) {
	row, e := r.queries.UpdateIndicatorAccessFlag(ctx, db.UpdateIndicatorAccessFlagParams{Enabled: flag.Enabled, AllowedRoleIds: flag.AllowedRoleIDs, Description: description, Indicator: string(flag.Indicator)})
	if e != nil {
		return adminmodel.IndicatorAccessFlag{}, fmt.Errorf("update indicator access flag: %w", e)
	}
	return accessFlag(row), nil
}
func accessFlag(row db.IndicatorAccessFlag) adminmodel.IndicatorAccessFlag {
	return adminmodel.IndicatorAccessFlag{Indicator: adminmodel.Indicator(row.Indicator), Enabled: row.Enabled, AllowedRoleIDs: row.AllowedRoleIds, UpdatedAt: pgconv.TimestamptzPtr(row.UpdatedAt)}
}
