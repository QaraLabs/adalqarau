package exports

import (
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_CreateUnload(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		unload  export.Unload
		nextID  int64
		failAll error
		wantID  int64
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful create returns after durable repository insert",
			unload: export.Unload{
				Author:      "testuser",
				OwnerUserID: 7,
				Indicator:   export.IndicatorContractDiff,
				Status:      export.UnloadStatusCreated,
			},
			nextID:  123,
			wantID:  123,
			wantErr: assert.NoError,
		},
		{
			name: "repository error on create",
			unload: export.Unload{
				Author:      "testuser",
				OwnerUserID: 7,
				Indicator:   export.IndicatorContractDiff,
				Status:      export.UnloadStatusCreated,
			},
			nextID:  123,
			failAll: errors.New("database error"),
			wantID:  0,
			wantErr: assert.Error,
		},
		{
			name: "create unload with different indicator",
			unload: export.Unload{
				Author:      "adminuser",
				OwnerUserID: 8,
				Indicator:   export.IndicatorDumpingContracts,
				Status:      export.UnloadStatusCreated,
			},
			nextID:  456,
			wantID:  456,
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeRepository()
			repo.nextID = tt.nextID
			repo.failAll = tt.failAll
			telegram := &fakeTelegram{}
			service := newUseCaseService(repo, newFakeObjectStore(), telegram)

			gotID, err := service.CreateUnload(t.Context(), tt.unload)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantID, gotID)
			if tt.failAll == nil {
				stored := repo.row(gotID).unload
				assert.Equal(t, tt.unload.Author, stored.Author)
				assert.Equal(t, tt.unload.OwnerUserID, stored.OwnerUserID)
				assert.Equal(t, tt.unload.Indicator, stored.Indicator)
				assert.Equal(t, tt.unload.Status, stored.Status)
			}
			created, _, _ := telegram.sent()
			assert.Empty(t, created, "the creation notification is sent by the worker, not the request")
			scheduled, _ := service.scheduled()
			if tt.failAll == nil {
				assert.Equal(t, []int64{gotID}, scheduled, "the request is scheduled with its row")
			} else {
				assert.Empty(t, scheduled)
			}
		})
	}
}

func TestService_CreateUnloadRequiresOwner(t *testing.T) {
	t.Parallel()

	service := newUseCaseService(newFakeRepository(), newFakeObjectStore(), &fakeTelegram{})

	_, err := service.CreateUnload(t.Context(), export.Unload{Status: export.UnloadStatusCreated})

	require.ErrorContains(t, err, "owner user ID is required")
}

func TestService_CreateUnloadFailsWithoutItsWork(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	service := newUseCaseService(repo, newFakeObjectStore(), &fakeTelegram{})
	expected := errors.New("queue is down")
	service.fakeQueue().err = expected

	_, err := service.CreateUnload(t.Context(), export.Unload{OwnerUserID: 7, Status: export.UnloadStatusCreated})

	require.ErrorIs(t, err, expected)
	assert.Empty(t, repo.rows, "a request nobody would generate is not recorded")
}
