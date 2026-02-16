package admin_test

import (
	"context"
	"errors"
	"testing"
	"time"

	adminrepo "github.com/DACA-Project/daca/src/backend/internal/repository/admin"
	"github.com/DACA-Project/daca/src/backend/internal/service/admin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockRepository implements admin.Repository for testing.
type MockRepository struct {
	getTableStats        func(ctx context.Context) ([]adminrepo.TableStats, error)
	getRecentUserActions func(ctx context.Context, filter adminrepo.UserActionsFilter) ([]adminrepo.UserAction, int64, error)
	getCompanyReports    func(ctx context.Context, filter adminrepo.CompanyReportsFilter) ([]adminrepo.CompanyReport, error)
	countCompanyReports  func(ctx context.Context, filter adminrepo.CompanyReportsFilter) (int64, error)
	getCompanyReportByID func(ctx context.Context, reportID int64) (*adminrepo.CompanyReport, error)
	deleteCompanyReport  func(ctx context.Context, reportID int64) error
	getUnloadByID        func(ctx context.Context, unloadID int64) (*adminrepo.Unload, error)
	getUnloads           func(ctx context.Context, filter adminrepo.UnloadsFilter) ([]adminrepo.Unload, error)
	countUnloads         func(ctx context.Context, filter adminrepo.UnloadsFilter) (int64, error)
	deleteUnloadByID     func(ctx context.Context, unloadID int64) error
	listUnloadURLs       func(ctx context.Context) ([]string, error)
	listReportObjects    func(ctx context.Context) ([]adminrepo.StorageObject, error)
	truncateExports      func(ctx context.Context) error
	hasRunningJob        func(ctx context.Context, jobName string) (bool, error)
	getJobsState         func(ctx context.Context, jobNames []string) (map[string]adminrepo.JobState, error)
}

func (m *MockRepository) GetTableStats(ctx context.Context) ([]adminrepo.TableStats, error) {
	if m.getTableStats != nil {
		return m.getTableStats(ctx)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetRecentUserActions(
	ctx context.Context,
	filter adminrepo.UserActionsFilter,
) ([]adminrepo.UserAction, int64, error) {
	if m.getRecentUserActions != nil {
		return m.getRecentUserActions(ctx, filter)
	}
	return nil, 0, errors.New("not implemented")
}

func (m *MockRepository) GetCompanyReports(
	ctx context.Context,
	filter adminrepo.CompanyReportsFilter,
) ([]adminrepo.CompanyReport, error) {
	if m.getCompanyReports != nil {
		return m.getCompanyReports(ctx, filter)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) CountCompanyReports(
	ctx context.Context,
	filter adminrepo.CompanyReportsFilter,
) (int64, error) {
	if m.countCompanyReports != nil {
		return m.countCompanyReports(ctx, filter)
	}
	return 0, errors.New("not implemented")
}

func (m *MockRepository) GetCompanyReportByID(
	ctx context.Context,
	reportID int64,
) (*adminrepo.CompanyReport, error) {
	if m.getCompanyReportByID != nil {
		return m.getCompanyReportByID(ctx, reportID)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) DeleteCompanyReportByID(
	ctx context.Context,
	reportID int64,
) error {
	if m.deleteCompanyReport != nil {
		return m.deleteCompanyReport(ctx, reportID)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) GetUnloadByID(
	ctx context.Context,
	unloadID int64,
) (*adminrepo.Unload, error) {
	if m.getUnloadByID != nil {
		return m.getUnloadByID(ctx, unloadID)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetUnloads(
	ctx context.Context,
	filter adminrepo.UnloadsFilter,
) ([]adminrepo.Unload, error) {
	if m.getUnloads != nil {
		return m.getUnloads(ctx, filter)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) CountUnloads(
	ctx context.Context,
	filter adminrepo.UnloadsFilter,
) (int64, error) {
	if m.countUnloads != nil {
		return m.countUnloads(ctx, filter)
	}
	return 0, errors.New("not implemented")
}

func (m *MockRepository) DeleteUnloadByID(ctx context.Context, unloadID int64) error {
	if m.deleteUnloadByID != nil {
		return m.deleteUnloadByID(ctx, unloadID)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) ListUnloadURLs(ctx context.Context) ([]string, error) {
	if m.listUnloadURLs != nil {
		return m.listUnloadURLs(ctx)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) ListCompanyReportStorageObjects(
	ctx context.Context,
) ([]adminrepo.StorageObject, error) {
	if m.listReportObjects != nil {
		return m.listReportObjects(ctx)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) TruncateExportsTables(ctx context.Context) error {
	if m.truncateExports != nil {
		return m.truncateExports(ctx)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) HasRunningJob(ctx context.Context, jobName string) (bool, error) {
	if m.hasRunningJob != nil {
		return m.hasRunningJob(ctx, jobName)
	}
	return false, nil
}

func (m *MockRepository) GetJobsState(
	ctx context.Context,
	jobNames []string,
) (map[string]adminrepo.JobState, error) {
	if m.getJobsState != nil {
		return m.getJobsState(ctx, jobNames)
	}
	return map[string]adminrepo.JobState{}, nil
}

func TestNewService(t *testing.T) {
	t.Parallel()

	repo := &MockRepository{}
	service := admin.NewService(repo)

	assert.NotNil(t, service)
}

func TestService_GetTableStats_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	expectedStats := []adminrepo.TableStats{
		{Name: "users", RowCount: 100},
		{Name: "contracts", RowCount: 5000},
		{Name: "indicators", RowCount: 200},
	}

	repo := &MockRepository{
		getTableStats: func(_ context.Context) ([]adminrepo.TableStats, error) {
			return expectedStats, nil
		},
	}

	service := admin.NewService(repo)
	result, err := service.GetTableStats(ctx)

	require.NoError(t, err)
	require.Len(t, result, 3)
	assert.Equal(t, "users", result[0].Name)
	assert.Equal(t, int64(100), result[0].RowCount)
	assert.Equal(t, "contracts", result[1].Name)
	assert.Equal(t, int64(5000), result[1].RowCount)
	assert.Equal(t, "indicators", result[2].Name)
	assert.Equal(t, int64(200), result[2].RowCount)
}

func TestService_GetTableStats_Empty(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	repo := &MockRepository{
		getTableStats: func(_ context.Context) ([]adminrepo.TableStats, error) {
			return []adminrepo.TableStats{}, nil
		},
	}

	service := admin.NewService(repo)
	result, err := service.GetTableStats(ctx)

	require.NoError(t, err)
	assert.Empty(t, result)
}

func TestService_GetTableStats_Error(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	repo := &MockRepository{
		getTableStats: func(_ context.Context) ([]adminrepo.TableStats, error) {
			return nil, errors.New("database connection error")
		},
	}

	service := admin.NewService(repo)
	result, err := service.GetTableStats(ctx)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "database connection error")
}

func TestService_GetRecentUserActions_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	reason := "Test reason"
	now := time.Now()

	repoActions := []adminrepo.UserAction{
		{
			ID:          1,
			Login:       "user1",
			FullName:    "User One",
			Indicator:   1,
			IndicatorID: 100,
			Status:      1,
			Reason:      &reason,
			CreatedAt:   now,
			IsLatest:    true,
		},
		{
			ID:          2,
			Login:       "user2",
			FullName:    "User Two",
			Indicator:   2,
			IndicatorID: 200,
			Status:      2,
			Reason:      nil,
			CreatedAt:   now.Add(-time.Hour),
			IsLatest:    false,
		},
	}

	repo := &MockRepository{
		getRecentUserActions: func(_ context.Context, filter adminrepo.UserActionsFilter) ([]adminrepo.UserAction, int64, error) {
			assert.Equal(t, "", filter.Login)
			assert.Equal(t, int32(20), filter.Limit)
			assert.Equal(t, int32(0), filter.Offset)
			return repoActions, 50, nil
		},
	}

	service := admin.NewService(repo)
	filter := admin.UserActionsFilter{
		Page:  1,
		Limit: 20,
	}

	result, err := service.GetRecentUserActions(ctx, filter)

	require.NoError(t, err)
	assert.Len(t, result.Actions, 2)
	assert.Equal(t, int64(50), result.TotalCount)
	assert.Equal(t, int32(1), result.CurrentPage)
	assert.Equal(t, int32(3), result.TotalPages) // ceil(50/20) = 3
	assert.Equal(t, int32(20), result.Limit)

	// Check first action
	assert.Equal(t, int64(1), result.Actions[0].ID)
	assert.Equal(t, "user1", result.Actions[0].Login)
	assert.Equal(t, "User One", result.Actions[0].FullName)
	assert.Equal(t, "Test reason", result.Actions[0].Reason)
	assert.True(t, result.Actions[0].IsLatest)

	// Check second action (nil reason should become empty string)
	assert.Equal(t, int64(2), result.Actions[1].ID)
	assert.Equal(t, "", result.Actions[1].Reason)
	assert.False(t, result.Actions[1].IsLatest)
}

func TestService_GetRecentUserActions_DefaultPagination(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	var capturedFilter adminrepo.UserActionsFilter

	repo := &MockRepository{
		getRecentUserActions: func(_ context.Context, filter adminrepo.UserActionsFilter) ([]adminrepo.UserAction, int64, error) {
			capturedFilter = filter
			return []adminrepo.UserAction{}, 0, nil
		},
	}

	service := admin.NewService(repo)

	// Pass filter with zero/negative values to test defaults
	filter := admin.UserActionsFilter{
		Page:  0,
		Limit: 0,
	}

	_, err := service.GetRecentUserActions(ctx, filter)

	require.NoError(t, err)
	assert.Equal(t, int32(20), capturedFilter.Limit) // Default limit
	assert.Equal(t, int32(0), capturedFilter.Offset) // (1-1) * 20 = 0
}

func TestService_GetRecentUserActions_WithLoginFilter(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	var capturedFilter adminrepo.UserActionsFilter

	repo := &MockRepository{
		getRecentUserActions: func(_ context.Context, filter adminrepo.UserActionsFilter) ([]adminrepo.UserAction, int64, error) {
			capturedFilter = filter
			return []adminrepo.UserAction{}, 0, nil
		},
	}

	service := admin.NewService(repo)
	filter := admin.UserActionsFilter{
		Login: "testuser",
		Page:  1,
		Limit: 10,
	}

	_, err := service.GetRecentUserActions(ctx, filter)

	require.NoError(t, err)
	assert.Equal(t, "testuser", capturedFilter.Login)
}

func TestService_GetRecentUserActions_Pagination(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		page           int32
		limit          int32
		expectedOffset int32
	}{
		{
			name:           "first page",
			page:           1,
			limit:          20,
			expectedOffset: 0,
		},
		{
			name:           "second page",
			page:           2,
			limit:          20,
			expectedOffset: 20,
		},
		{
			name:           "third page with custom limit",
			page:           3,
			limit:          10,
			expectedOffset: 20,
		},
		{
			name:           "large page number",
			page:           100,
			limit:          25,
			expectedOffset: 2475, // (100-1) * 25
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			var capturedFilter adminrepo.UserActionsFilter

			repo := &MockRepository{
				getRecentUserActions: func(_ context.Context, filter adminrepo.UserActionsFilter) ([]adminrepo.UserAction, int64, error) {
					capturedFilter = filter
					return []adminrepo.UserAction{}, 100, nil
				},
			}

			service := admin.NewService(repo)
			filter := admin.UserActionsFilter{
				Page:  tc.page,
				Limit: tc.limit,
			}

			_, err := service.GetRecentUserActions(ctx, filter)

			require.NoError(t, err)
			assert.Equal(t, tc.expectedOffset, capturedFilter.Offset)
			assert.Equal(t, tc.limit, capturedFilter.Limit)
		})
	}
}

func TestService_GetRecentUserActions_TotalPagesCalculation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		total         int64
		limit         int32
		expectedPages int32
	}{
		{
			name:          "exact division",
			total:         100,
			limit:         20,
			expectedPages: 5,
		},
		{
			name:          "with remainder",
			total:         101,
			limit:         20,
			expectedPages: 6,
		},
		{
			name:          "less than one page",
			total:         5,
			limit:         20,
			expectedPages: 1,
		},
		{
			name:          "zero items",
			total:         0,
			limit:         20,
			expectedPages: 0,
		},
		{
			name:          "single item",
			total:         1,
			limit:         20,
			expectedPages: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			repo := &MockRepository{
				getRecentUserActions: func(_ context.Context, _ adminrepo.UserActionsFilter) ([]adminrepo.UserAction, int64, error) {
					return []adminrepo.UserAction{}, tc.total, nil
				},
			}

			service := admin.NewService(repo)
			filter := admin.UserActionsFilter{
				Page:  1,
				Limit: tc.limit,
			}

			result, err := service.GetRecentUserActions(ctx, filter)

			require.NoError(t, err)
			assert.Equal(t, tc.expectedPages, result.TotalPages)
		})
	}
}

func TestService_GetRecentUserActions_Error(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	repo := &MockRepository{
		getRecentUserActions: func(_ context.Context, _ adminrepo.UserActionsFilter) ([]adminrepo.UserAction, int64, error) {
			return nil, 0, errors.New("database error")
		},
	}

	service := admin.NewService(repo)
	filter := admin.UserActionsFilter{
		Page:  1,
		Limit: 20,
	}

	result, err := service.GetRecentUserActions(ctx, filter)

	require.Error(t, err)
	assert.Equal(t, admin.UserActionsResult{}, result)
	assert.Contains(t, err.Error(), "database error")
}

func TestService_GetRecentUserActions_EmptyResult(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	repo := &MockRepository{
		getRecentUserActions: func(_ context.Context, _ adminrepo.UserActionsFilter) ([]adminrepo.UserAction, int64, error) {
			return []adminrepo.UserAction{}, 0, nil
		},
	}

	service := admin.NewService(repo)
	filter := admin.UserActionsFilter{
		Page:  1,
		Limit: 20,
	}

	result, err := service.GetRecentUserActions(ctx, filter)

	require.NoError(t, err)
	assert.Empty(t, result.Actions)
	assert.Equal(t, int64(0), result.TotalCount)
	assert.Equal(t, int32(0), result.TotalPages)
}
