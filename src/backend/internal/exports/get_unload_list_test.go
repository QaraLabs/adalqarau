package exports

import (
	"errors"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/stretchr/testify/assert"
)

func TestService_GetUnloadList(t *testing.T) {
	t.Parallel()

	admin := export.AccessScope{UserID: 1, Login: "admin", AdminOverride: true, AllRegions: true}
	updatedAt := time.Date(2026, time.July, 24, 12, 0, 0, 0, time.UTC)
	older := export.Unload{
		ID:        1,
		Author:    "user1",
		Indicator: export.IndicatorContractDiff,
		Status:    export.UnloadStatusCompleted,
		UpdatedAt: updatedAt,
	}
	newer := export.Unload{
		ID:        2,
		Author:    "user2",
		Indicator: export.IndicatorDumpingContracts,
		Status:    export.UnloadStatusInProgress,
		UpdatedAt: updatedAt.Add(time.Minute),
	}

	tests := []struct {
		name        string
		stored      []export.Unload
		scope       export.AccessScope
		failAll     error
		wantUnloads []export.Unload
		wantErr     assert.ErrorAssertionFunc
	}{
		{
			name:        "successful get unload list",
			stored:      []export.Unload{older, newer},
			scope:       admin,
			wantUnloads: []export.Unload{newer, older},
			wantErr:     assert.NoError,
		},
		{
			name:        "repository error",
			stored:      []export.Unload{older, newer},
			scope:       admin,
			failAll:     errors.New("database error"),
			wantUnloads: nil,
			wantErr:     assert.Error,
		},
		{
			name:        "empty unload list",
			scope:       admin,
			wantUnloads: []export.Unload{},
			wantErr:     assert.NoError,
		},
		{
			name:        "the full list needs an admin scope",
			stored:      []export.Unload{older, newer},
			scope:       export.AccessScope{UserID: 7, Login: "user1"},
			wantUnloads: []export.Unload{},
			wantErr:     assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeRepository()
			repo.seed(tt.stored...)
			repo.failAll = tt.failAll
			service := newUseCaseService(repo, newFakeObjectStore(), &fakeTelegram{})

			gotUnloads, err := service.GetUnloadList(t.Context(), tt.scope)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantUnloads, gotUnloads)
		})
	}
}

func TestService_GetUnloadListByLogin(t *testing.T) {
	t.Parallel()

	own := export.Unload{
		ID:          1,
		Author:      "testuser",
		OwnerUserID: 7,
		Indicator:   export.IndicatorContractDiff,
		Status:      export.UnloadStatusCompleted,
	}
	foreign := export.Unload{
		ID:          2,
		Author:      "otheruser",
		OwnerUserID: 8,
		Indicator:   export.IndicatorContractDiff,
		Status:      export.UnloadStatusCompleted,
	}
	listed := own
	listed.OwnerUserID = 0

	tests := []struct {
		name        string
		login       string
		scope       export.AccessScope
		failAll     error
		wantUnloads []export.Unload
		wantErr     assert.ErrorAssertionFunc
	}{
		{
			name:        "successful get unload list by login",
			login:       "testuser",
			scope:       export.AccessScope{UserID: 7, Login: "testuser"},
			wantUnloads: []export.Unload{listed},
			wantErr:     assert.NoError,
		},
		{
			name:        "repository error",
			login:       "testuser",
			scope:       export.AccessScope{UserID: 7, Login: "testuser"},
			failAll:     errors.New("database error"),
			wantUnloads: nil,
			wantErr:     assert.Error,
		},
		{
			name:        "empty result for user with no unloads",
			login:       "newuser",
			scope:       export.AccessScope{UserID: 9, Login: "newuser"},
			wantUnloads: []export.Unload{},
			wantErr:     assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeRepository()
			repo.seed(own, foreign)
			repo.failAll = tt.failAll
			service := newUseCaseService(repo, newFakeObjectStore(), &fakeTelegram{})

			gotUnloads, err := service.GetUnloadListByLogin(t.Context(), tt.login, tt.scope)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantUnloads, gotUnloads)
		})
	}
}
