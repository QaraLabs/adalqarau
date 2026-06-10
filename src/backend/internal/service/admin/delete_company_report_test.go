package admin_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	adminrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type DeleteReportRepositoryMock struct {
	MockRepository
	getCompanyReportByID    func(ctx context.Context, reportID int64) (*adminrepo.CompanyReport, error)
	deleteCompanyReportByID func(ctx context.Context, reportID int64) error
}

func (m *DeleteReportRepositoryMock) GetCompanyReportByID(
	ctx context.Context,
	reportID int64,
) (*adminrepo.CompanyReport, error) {
	if m.getCompanyReportByID != nil {
		return m.getCompanyReportByID(ctx, reportID)
	}
	return nil, errors.New("not implemented")
}

func (m *DeleteReportRepositoryMock) DeleteCompanyReportByID(
	ctx context.Context,
	reportID int64,
) error {
	if m.deleteCompanyReportByID != nil {
		return m.deleteCompanyReportByID(ctx, reportID)
	}
	return errors.New("not implemented")
}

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
	return context_info.SetContextInfo(ctx, context_info.ContextInfo{
		UserID:   1,
		Username: "admin",
		Name:     "Admin",
		Regions:  region.Regions{},
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
	})
}

func userContext(ctx context.Context) context.Context {
	return context_info.SetContextInfo(ctx, context_info.ContextInfo{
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
		markCalled    bool
	)

	repo := &DeleteReportRepositoryMock{
		getCompanyReportByID: func(_ context.Context, reportID int64) (*adminrepo.CompanyReport, error) {
			assert.Equal(t, int64(11), reportID)
			return &adminrepo.CompanyReport{
				ID:        reportID,
				Bucket:    "reports-bucket",
				ObjectKey: "reports/company/1/report.docx",
				IsDeleted: false,
			}, nil
		},
		deleteCompanyReportByID: func(_ context.Context, reportID int64) error {
			assert.Equal(t, int64(11), reportID)
			markCalled = true
			return nil
		},
	}

	storage := &ReportStorageMock{
		bucket: "fallback-bucket",
		deleteFile: func(_ context.Context, bucket, key string) error {
			deletedBucket = bucket
			deletedKey = key
			return nil
		},
	}

	service := admin.NewService(repo, storage)

	err := service.DeleteCompanyReport(ctx, 11)
	require.NoError(t, err)
	assert.Equal(t, "reports-bucket", deletedBucket)
	assert.Equal(t, "reports/company/1/report.docx", deletedKey)
	assert.True(t, markCalled)
}

func TestDeleteCompanyReport_UsesDefaultBucket(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	var deletedBucket string

	repo := &DeleteReportRepositoryMock{
		getCompanyReportByID: func(_ context.Context, reportID int64) (*adminrepo.CompanyReport, error) {
			return &adminrepo.CompanyReport{
				ID:        reportID,
				Bucket:    "",
				ObjectKey: "reports/company/2/report.docx",
			}, nil
		},
		deleteCompanyReportByID: func(_ context.Context, _ int64) error {
			return nil
		},
	}

	storage := &ReportStorageMock{
		bucket: "default-bucket",
		deleteFile: func(_ context.Context, bucket, _ string) error {
			deletedBucket = bucket
			return nil
		},
	}

	service := admin.NewService(repo, storage)

	err := service.DeleteCompanyReport(ctx, 7)
	require.NoError(t, err)
	assert.Equal(t, "default-bucket", deletedBucket)
}

func TestDeleteCompanyReport_AlreadyDeleted(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	var markCalled bool
	var deleteCalled bool

	repo := &DeleteReportRepositoryMock{
		getCompanyReportByID: func(_ context.Context, reportID int64) (*adminrepo.CompanyReport, error) {
			return &adminrepo.CompanyReport{
				ID:        reportID,
				IsDeleted: true,
			}, nil
		},
		deleteCompanyReportByID: func(_ context.Context, _ int64) error {
			markCalled = true
			return nil
		},
	}

	storage := &ReportStorageMock{
		deleteFile: func(_ context.Context, _, _ string) error {
			deleteCalled = true
			return nil
		},
	}

	service := admin.NewService(repo, storage)

	err := service.DeleteCompanyReport(ctx, 42)
	require.NoError(t, err)
	assert.False(t, markCalled)
	assert.False(t, deleteCalled)
}

func TestDeleteCompanyReport_NotFound(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	repo := &DeleteReportRepositoryMock{
		getCompanyReportByID: func(_ context.Context, _ int64) (*adminrepo.CompanyReport, error) {
			return nil, pgx.ErrNoRows
		},
	}

	storage := &ReportStorageMock{}
	service := admin.NewService(repo, storage)

	err := service.DeleteCompanyReport(ctx, 5)
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.NotFound, st.Code())
}

func TestDeleteCompanyReport_InvalidID(t *testing.T) {
	t.Parallel()

	service := admin.NewService(&DeleteReportRepositoryMock{}, &ReportStorageMock{})

	err := service.DeleteCompanyReport(t.Context(), 0)
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
}

func TestDeleteCompanyReport_NoAdminRole(t *testing.T) {
	t.Parallel()

	ctx := userContext(t.Context())

	service := admin.NewService(&DeleteReportRepositoryMock{}, &ReportStorageMock{})

	err := service.DeleteCompanyReport(ctx, 1)
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.PermissionDenied, st.Code())
}

func TestDeleteCompanyReport_StorageDeleteError(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	repo := &DeleteReportRepositoryMock{
		getCompanyReportByID: func(_ context.Context, reportID int64) (*adminrepo.CompanyReport, error) {
			return &adminrepo.CompanyReport{
				ID:        reportID,
				Bucket:    "reports-bucket",
				ObjectKey: "reports/company/5/report.docx",
			}, nil
		},
	}

	storage := &ReportStorageMock{
		deleteFile: func(_ context.Context, _, _ string) error {
			return errors.New("storage unavailable")
		},
	}

	service := admin.NewService(repo, storage)

	err := service.DeleteCompanyReport(ctx, 5)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "delete report file")
}

func TestDeleteCompanyReport_StorageNotConfigured(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())
	service := admin.NewService(&DeleteReportRepositoryMock{})

	err := service.DeleteCompanyReport(ctx, 5)
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
}
