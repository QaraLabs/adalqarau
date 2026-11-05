package admin_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ReportStorageMock struct {
	bucket     string
	deleteFile func(ctx context.Context, bucket, key string) error
}

func (m *ReportStorageMock) DeleteFile(
	ctx context.Context,
	bucket, key string,
) error {
	if m.deleteFile != nil {
		return m.deleteFile(ctx, bucket, key)
	}
	return nil
}

func (m *ReportStorageMock) GetBucket() string {
	return m.bucket
}

func adminContext(ctx context.Context) context.Context {
	return authctx.SetContextInfo(ctx, authctx.ContextInfo{
		UserID:   1,
		Username: "admin",
		Name:     "Admin",
		Regions:  region.Regions{},
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
	})
}

func userContext(ctx context.Context) context.Context {
	return authctx.SetContextInfo(ctx, authctx.ContextInfo{
		UserID:   2,
		Username: "user",
		Name:     "User",
		Regions:  region.Regions{},
		Roles:    auth.UserRoles{auth.UserRoleUser},
	})
}

func TestDeleteCompanyReport_Success(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	var (
		deletedBucket string
		deletedKey    string
	)

	dbStub := &adminDBStub{
		queueOnDelete: [][]any{{int64(1), "reports-bucket", "reports/company/1/report.docx"}},
		reportByID: companyReportValues(
			11,
			"000000000001",
			time.Now(),
			"reports-bucket",
			"reports/company/1/report.docx",
			false,
		),
	}

	storage := &ReportStorageMock{
		bucket: "fallback-bucket",
		deleteFile: func(_ context.Context, bucket, key string) error {
			deletedBucket = bucket
			deletedKey = key
			return nil
		},
	}

	service := newAdminService(dbStub, storage)

	err := service.DeleteCompanyReport(ctx, 11)
	require.NoError(t, err)
	assert.Equal(t, "reports-bucket", deletedBucket)
	assert.Equal(t, "reports/company/1/report.docx", deletedKey)
	assert.Equal(t, int64(11), dbStub.deletedReportID)
}

func TestDeleteCompanyReport_UsesDefaultBucket(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	var deletedBucket string

	dbStub := &adminDBStub{
		queueOnDelete: [][]any{{int64(1), "default-bucket", "reports/company/2/report.docx"}},
		reportByID: companyReportValues(
			7,
			"000000000001",
			time.Now(),
			"",
			"reports/company/2/report.docx",
			false,
		),
	}

	storage := &ReportStorageMock{
		bucket: "default-bucket",
		deleteFile: func(_ context.Context, bucket, _ string) error {
			deletedBucket = bucket
			return nil
		},
	}

	service := newAdminService(dbStub, storage)

	err := service.DeleteCompanyReport(ctx, 7)
	require.NoError(t, err)
	assert.Equal(t, "default-bucket", deletedBucket)
}

func TestDeleteCompanyReport_AlreadyDeleted(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	var deleteCalled bool

	dbStub := &adminDBStub{
		reportByID: companyReportValues(42, "000000000001", time.Now(), "", "", true),
	}

	storage := &ReportStorageMock{
		deleteFile: func(_ context.Context, _, _ string) error {
			deleteCalled = true
			return nil
		},
	}

	service := newAdminService(dbStub, storage)

	err := service.DeleteCompanyReport(ctx, 42)
	require.NoError(t, err)
	assert.Equal(t, int64(0), dbStub.deletedReportID)
	assert.False(t, deleteCalled)
}

func TestDeleteCompanyReport_NotFound(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	storage := &ReportStorageMock{}
	service := newAdminService(&adminDBStub{reportByIDErr: pgx.ErrNoRows}, storage)

	err := service.DeleteCompanyReport(ctx, 5)
	require.Error(t, err)
	assertApplicationError(t, err, apperror.CategoryNotFound, apperror.ReasonReportNotFound)
}

func TestDeleteCompanyReport_InvalidID(t *testing.T) {
	t.Parallel()

	service := newAdminService(&adminDBStub{}, &ReportStorageMock{})

	err := service.DeleteCompanyReport(t.Context(), 0)
	require.Error(t, err)
	assertApplicationError(t, err, apperror.CategoryInvalidArgument, apperror.ReasonInvalidReportID)
}

func TestDeleteCompanyReport_NoAdminRole(t *testing.T) {
	t.Parallel()

	ctx := userContext(t.Context())

	service := newAdminService(&adminDBStub{}, &ReportStorageMock{})

	err := service.DeleteCompanyReport(ctx, 1)
	require.Error(t, err)
	assertApplicationError(t, err, apperror.CategoryPermissionDenied, apperror.ReasonAdminRequired)
}

func TestDeleteCompanyReport_StorageFailureLeavesDurableQueue(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	dbStub := &adminDBStub{
		queueOnDelete: [][]any{{int64(1), "reports-bucket", "reports/company/5/report.docx"}},
		reportByID: companyReportValues(
			5,
			"000000000001",
			time.Now(),
			"reports-bucket",
			"reports/company/5/report.docx",
			false,
		),
	}

	storage := &ReportStorageMock{
		deleteFile: func(_ context.Context, _, _ string) error {
			return errors.New("storage unavailable")
		},
	}

	service := newAdminService(dbStub, storage)

	err := service.DeleteCompanyReport(ctx, 5)
	require.NoError(t, err)
	assert.Equal(t, int64(5), dbStub.deletedReportID)
	assert.Len(t, dbStub.queuedObjects, 1)
}

func TestDeleteCompanyReport_DatabaseErrorDoesNotDeleteObject(t *testing.T) {
	t.Parallel()
	dbStub := &adminDBStub{
		reportByID:      companyReportValues(5, "000000000001", time.Now(), "reports", "report.docx", false),
		deleteReportErr: errors.New("database unavailable"),
	}
	storageCalled := false
	storage := &ReportStorageMock{deleteFile: func(context.Context, string, string) error {
		storageCalled = true
		return nil
	}}

	err := newAdminService(dbStub, storage).DeleteCompanyReport(adminContext(t.Context()), 5)
	require.Error(t, err)
	assert.False(t, storageCalled)
	assert.Empty(t, dbStub.queuedObjects)
}

func TestNewServiceRequiresReportStorage(t *testing.T) {
	t.Parallel()

	service, err := admin.NewService(admin.Dependencies{})
	require.Nil(t, service)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "repository is required")

	service, err = admin.NewService(admin.Dependencies{
		Repository: admin.NewStore(db.New(&adminDBStub{})),
	})
	require.Nil(t, service)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "report storage is required")

	service, err = admin.NewService(admin.Dependencies{
		Repository: admin.NewStore(db.New(&adminDBStub{})), ReportStorage: noopReportStorage{},
	})
	require.Nil(t, service)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "job control is required")

	service, err = admin.NewService(admin.Dependencies{
		Repository: admin.NewStore(db.New(&adminDBStub{})), ReportStorage: noopReportStorage{}, Jobs: noJobs{},
	})
	require.Nil(t, service)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "logger is required")
}

func assertApplicationError(t *testing.T, err error, category apperror.Category, reason apperror.Reason) {
	t.Helper()
	var applicationError *apperror.Error
	require.ErrorAs(t, err, &applicationError)
	assert.Equal(t, category, applicationError.Category())
	assert.Equal(t, reason, applicationError.Reason())
}
