package admin_test

import (
	"errors"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewService(t *testing.T) {
	t.Parallel()

	service := newAdminService(&adminDBStub{})

	assert.NotNil(t, service)
}

func TestService_GetRecentUserActions_Success(t *testing.T) {
	t.Parallel()

	reason := "Test reason"
	arity := int16(3)
	now := time.Now()
	dbStub := &adminDBStub{
		recentActions: [][]any{
			{int64(1), "user1", "User One", int32(7), int64(100), &arity, int32(1), &reason, now, true},
			{
				int64(2),
				"user2",
				"User Two",
				int32(2),
				int64(200),
				nil,
				int32(2),
				nil,
				now.Add(-time.Hour),
				false,
			},
		},
		recentActionsTotal: 50,
	}

	service := newAdminService(dbStub)
	result, err := service.GetRecentUserActions(t.Context(), admin.UserActionsFilter{
		Page:  1,
		Limit: 20,
	})

	require.NoError(t, err)
	require.Len(t, result.Actions, 2)
	assert.Equal(t, int64(50), result.TotalCount)
	assert.Equal(t, int32(1), result.CurrentPage)
	assert.Equal(t, int32(3), result.TotalPages)
	assert.Equal(t, int32(20), result.Limit)
	assert.Equal(t, int64(1), result.Actions[0].ID)
	assert.Equal(t, "user1", result.Actions[0].Login)
	assert.Equal(t, "User One", result.Actions[0].FullName)
	assert.Equal(t, "Test reason", result.Actions[0].Reason)
	assert.Equal(t, int32(3), result.Actions[0].JointBidderArity)
	assert.True(t, result.Actions[0].IsLatest)
	assert.Equal(t, int64(2), result.Actions[1].ID)
	assert.Equal(t, "", result.Actions[1].Reason)
	assert.False(t, result.Actions[1].IsLatest)
	assert.Nil(t, dbStub.recentActionsArgs[0])
	assert.Equal(t, int32(0), dbStub.recentActionsArgs[1])
	assert.Equal(t, int32(20), dbStub.recentActionsArgs[2])
}

func TestService_GetRecentUserActions_DefaultPagination(t *testing.T) {
	t.Parallel()

	dbStub := &adminDBStub{}
	service := newAdminService(dbStub)

	_, err := service.GetRecentUserActions(t.Context(), admin.UserActionsFilter{})

	require.NoError(t, err)
	assert.Equal(t, int32(0), dbStub.recentActionsArgs[1])
	assert.Equal(t, int32(20), dbStub.recentActionsArgs[2])
}

func TestService_GetRecentUserActions_WithLoginFilter(t *testing.T) {
	t.Parallel()

	dbStub := &adminDBStub{}
	service := newAdminService(dbStub)

	_, err := service.GetRecentUserActions(t.Context(), admin.UserActionsFilter{
		Login: "testuser",
		Page:  1,
		Limit: 10,
	})

	require.NoError(t, err)
	assert.Equal(t, "testuser", optionalStringValue(dbStub.recentActionsArgs[0]))
	assert.Equal(t, "testuser", optionalStringValue(dbStub.recentCountArgs[0]))
}

func TestService_GetRecentUserActions_Pagination(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		page       int32
		limit      int32
		wantOffset int32
	}{
		{name: "first page", page: 1, limit: 20, wantOffset: 0},
		{name: "second page", page: 2, limit: 20, wantOffset: 20},
		{name: "third page with custom limit", page: 3, limit: 10, wantOffset: 20},
		{name: "large page number", page: 100, limit: 25, wantOffset: 2475},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dbStub := &adminDBStub{recentActionsTotal: 100}
			service := newAdminService(dbStub)

			_, err := service.GetRecentUserActions(t.Context(), admin.UserActionsFilter{
				Page:  tt.page,
				Limit: tt.limit,
			})

			require.NoError(t, err)
			assert.Equal(t, tt.wantOffset, dbStub.recentActionsArgs[1])
			assert.Equal(t, tt.limit, dbStub.recentActionsArgs[2])
		})
	}
}

func TestService_GetRecentUserActions_TotalPagesCalculation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		total     int64
		limit     int32
		wantPages int32
	}{
		{name: "exact division", total: 100, limit: 20, wantPages: 5},
		{name: "with remainder", total: 101, limit: 20, wantPages: 6},
		{name: "less than one page", total: 5, limit: 20, wantPages: 1},
		{name: "zero items", total: 0, limit: 20, wantPages: 0},
		{name: "single item", total: 1, limit: 20, wantPages: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dbStub := &adminDBStub{recentActionsTotal: tt.total}
			service := newAdminService(dbStub)

			result, err := service.GetRecentUserActions(t.Context(), admin.UserActionsFilter{
				Page:  1,
				Limit: tt.limit,
			})

			require.NoError(t, err)
			assert.Equal(t, tt.wantPages, result.TotalPages)
		})
	}
}

func TestService_GetRecentUserActions_Error(t *testing.T) {
	t.Parallel()

	dbStub := &adminDBStub{recentActionsErr: errors.New("database error")}
	service := newAdminService(dbStub)

	result, err := service.GetRecentUserActions(t.Context(), admin.UserActionsFilter{
		Page:  1,
		Limit: 20,
	})

	require.Error(t, err)
	assert.Equal(t, admin.UserActionsResult{}, result)
	assert.Contains(t, err.Error(), "database error")
}

func TestService_GetRecentUserActions_CountError(t *testing.T) {
	t.Parallel()

	dbStub := &adminDBStub{recentCountErr: errors.New("count error")}
	service := newAdminService(dbStub)

	result, err := service.GetRecentUserActions(t.Context(), admin.UserActionsFilter{
		Page:  1,
		Limit: 20,
	})

	require.Error(t, err)
	assert.Equal(t, admin.UserActionsResult{}, result)
	assert.Contains(t, err.Error(), "count error")
}

func TestService_GetRecentUserActions_EmptyResult(t *testing.T) {
	t.Parallel()

	dbStub := &adminDBStub{}
	service := newAdminService(dbStub)

	result, err := service.GetRecentUserActions(t.Context(), admin.UserActionsFilter{
		Page:  1,
		Limit: 20,
	})

	require.NoError(t, err)
	assert.Empty(t, result.Actions)
	assert.Equal(t, int64(0), result.TotalCount)
	assert.Equal(t, int32(0), result.TotalPages)
}
