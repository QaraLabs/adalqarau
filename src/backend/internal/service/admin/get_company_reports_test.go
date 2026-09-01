//nolint:errcheck
package admin_test

import (
	"math"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetCompanyReports_Success(t *testing.T) {
	t.Parallel()

	now := time.Now()
	isDeleted := false

	dbStub := &adminDBStub{
		companyReports: [][]any{
			companyReportValues(
				10,
				"000000000001",
				now,
				"reports-bucket",
				"reports/company/000000000001/x.docx",
				false,
			),
		},
		companyReportsTotal: 11,
	}

	svc := newAdminService(dbStub)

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
	assert.Equal(t, "9712", optionalStringValue(dbStub.companyReportsArgs[0]))
	require.NotNil(t, dbStub.companyReportsArgs[1])
	assert.Equal(t, isDeleted, *dbStub.companyReportsArgs[1].(*bool))
	assert.Equal(t, int64(10), dbStub.companyReportsArgs[2])
	assert.Equal(t, int32(10), dbStub.companyReportsArgs[3])
	assert.Equal(t, int64(11), result.TotalCount)
	assert.Equal(t, int32(2), result.CurrentPage)
	assert.Equal(t, int32(2), result.TotalPages)
	assert.Equal(t, int32(10), result.CurrentLimit)
	assert.Equal(t, int64(10), result.Reports[0].ID)
}

func TestGetCompanyReportsClampsLimitAndRejectsOffsetOverflow(t *testing.T) {
	t.Parallel()

	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID: 1, Username: "admin", Roles: auth.UserRoles{auth.UserRoleAdmin},
	})
	dbStub := &adminDBStub{}
	svc := newAdminService(dbStub)

	result, err := svc.GetCompanyReports(ctx, admin.CompanyReportsFilter{Page: 2, Limit: 1001})
	require.NoError(t, err)
	assert.Equal(t, int32(1000), result.CurrentLimit)
	assert.Equal(t, int64(1000), dbStub.companyReportsArgs[2])
	assert.Equal(t, int32(1000), dbStub.companyReportsArgs[3])

	_, err = svc.GetCompanyReports(ctx, admin.CompanyReportsFilter{Page: math.MaxInt32, Limit: 2})
	require.Error(t, err)
	assertApplicationError(t, err, apperror.CategoryInvalidArgument, apperror.ReasonInvalidPagination)
}

func TestGetCompanyReports_AccessDenied(t *testing.T) {
	t.Parallel()

	svc := newAdminService(&adminDBStub{})

	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID:   2,
		Username: "user",
		Name:     "User",
		Regions:  region.Regions{},
		Roles:    auth.UserRoles{auth.UserRoleUser},
	})

	_, err := svc.GetCompanyReports(ctx, admin.CompanyReportsFilter{})
	require.Error(t, err)
	assertApplicationError(t, err, apperror.CategoryPermissionDenied, apperror.ReasonAdminRequired)
}
