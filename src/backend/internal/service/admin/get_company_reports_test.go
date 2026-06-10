package admin_test

import (
	"context"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	adminrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetCompanyReports_Success(t *testing.T) {
	t.Parallel()

	now := time.Now()
	isDeleted := false

	repo := &MockRepository{
		getCompanyReports: func(_ context.Context, filter adminrepo.CompanyReportsFilter) ([]adminrepo.CompanyReport, error) {
			assert.Equal(t, "9712", filter.Bin)
			require.NotNil(t, filter.IsDeleted)
			assert.Equal(t, isDeleted, *filter.IsDeleted)
			assert.Equal(t, int32(10), filter.Limit)
			assert.Equal(t, int32(10), filter.Offset)
			return []adminrepo.CompanyReport{
				{
					ID:              10,
					Bin:             "971240017311",
					ReportDate:      now,
					RegionsScope:    "1,2",
					IndicatorsScope: "all",
					Bucket:          "reports-bucket",
					ObjectKey:       "reports/company/971240017311/x.docx",
					CreatedBy:       "admin",
					CreatedAt:       now,
					UpdatedAt:       now,
					IsDeleted:       false,
				},
			}, nil
		},
		countCompanyReports: func(_ context.Context, _ adminrepo.CompanyReportsFilter) (int64, error) {
			return 11, nil
		},
	}

	svc := admin.NewService(repo)

	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID:   1,
		Username: "admin",
		Name:     "Admin",
		Regions:  region.Regions{},
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
	})

	result, err := svc.GetCompanyReports(ctx, admin.CompanyReportsFilter{
		Bin:       "9712",
		IsDeleted: &isDeleted,
		Page:      2,
		Limit:     10,
	})

	require.NoError(t, err)
	require.Len(t, result.Reports, 1)
	assert.Equal(t, int64(11), result.TotalCount)
	assert.Equal(t, int32(2), result.CurrentPage)
	assert.Equal(t, int32(2), result.TotalPages)
	assert.Equal(t, int32(10), result.CurrentLimit)
	assert.Equal(t, int64(10), result.Reports[0].ID)
}

func TestGetCompanyReports_AccessDenied(t *testing.T) {
	t.Parallel()

	repo := &MockRepository{}
	svc := admin.NewService(repo)

	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID:   2,
		Username: "user",
		Name:     "User",
		Regions:  region.Regions{},
		Roles:    auth.UserRoles{auth.UserRoleUser},
	})

	_, err := svc.GetCompanyReports(ctx, admin.CompanyReportsFilter{})
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.PermissionDenied, st.Code())
}
