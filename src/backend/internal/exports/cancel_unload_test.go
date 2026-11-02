package exports

import (
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/stretchr/testify/assert"
)

// newUseCaseService wires the request-side use cases around the fakes.
func newUseCaseService(repo Repository, storage S3, telegram TelegramService) *Service {
	return newTestService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil,
		storage,
		config.ObjectStorage{},
		telegram,
		"test-secret",
	)
}

func TestService_CancelUnload(t *testing.T) {
	t.Parallel()

	owner := export.AccessScope{UserID: 7, Login: "owner"}
	tests := []struct {
		name       string
		unloadID   int64
		scope      export.AccessScope
		failAll    error
		wantStatus map[int64]export.Status
		wantErr    assert.ErrorAssertionFunc
	}{
		{
			name:     "successful cancel unload",
			unloadID: 123,
			scope:    owner,
			wantStatus: map[int64]export.Status{
				123: export.UnloadStatusCanceled,
				456: export.UnloadStatusInProgress,
			},
			wantErr: assert.NoError,
		},
		{
			name:     "repository error on cancel",
			unloadID: 123,
			scope:    owner,
			failAll:  errors.New("database error"),
			wantStatus: map[int64]export.Status{
				123: export.UnloadStatusCreated,
				456: export.UnloadStatusInProgress,
			},
			wantErr: assert.Error,
		},
		{
			name:     "cancel unload with different ID",
			unloadID: 456,
			scope:    owner,
			wantStatus: map[int64]export.Status{
				123: export.UnloadStatusCreated,
				456: export.UnloadStatusCanceled,
			},
			wantErr: assert.NoError,
		},
		{
			name:     "another user cannot cancel",
			unloadID: 123,
			scope:    export.AccessScope{UserID: 8, Login: "stranger"},
			wantStatus: map[int64]export.Status{
				123: export.UnloadStatusCreated,
				456: export.UnloadStatusInProgress,
			},
			wantErr: func(t assert.TestingT, err error, _ ...any) bool {
				return assert.ErrorIs(t, err, export.ErrUnloadNotFound)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeRepository()
			repo.seed(
				export.Unload{ID: 123, OwnerUserID: 7},
				export.Unload{ID: 456, OwnerUserID: 7, Status: export.UnloadStatusInProgress},
			)
			repo.failAll = tt.failAll
			service := newUseCaseService(repo, newFakeObjectStore(), &fakeTelegram{})

			err := service.CancelUnload(t.Context(), tt.unloadID, tt.scope)

			tt.wantErr(t, err)
			for id, want := range tt.wantStatus {
				assert.Equal(t, want, repo.row(id).unload.Status, "unload %d", id)
			}
		})
	}
}
