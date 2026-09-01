package admin_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	)

	dbStub := &adminDBStub{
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
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.NotFound, st.Code())
}

func TestDeleteCompanyReport_InvalidID(t *testing.T) {
	t.Parallel()

	service := newAdminService(&adminDBStub{}, &ReportStorageMock{})

	err := service.DeleteCompanyReport(t.Context(), 0)
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
}

func TestDeleteCompanyReport_NoAdminRole(t *testing.T) {
	t.Parallel()

	ctx := userContext(t.Context())

	service := newAdminService(&adminDBStub{}, &ReportStorageMock{})

	err := service.DeleteCompanyReport(ctx, 1)
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.PermissionDenied, st.Code())
}

func TestDeleteCompanyReport_StorageDeleteError(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	dbStub := &adminDBStub{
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
	require.Error(t, err)
	assert.Contains(t, err.Error(), "delete report file")
}

func TestDeleteCompanyReport_StorageNotConfigured(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())
	service := newAdminService(&adminDBStub{})

	err := service.DeleteCompanyReport(ctx, 5)
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
}
