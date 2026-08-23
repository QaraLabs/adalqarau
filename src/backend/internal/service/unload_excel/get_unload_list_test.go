package unloadexcel_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	unload_excel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_GetUnloadList(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
	}

	tests := []struct {
		name        string
		args        args
		prepare     func(mc *minimock.Controller) *mocks.RepositoryMock
		wantUnloads []export.Unload
		wantErr     assert.ErrorAssertionFunc
	}{
		{
			name: "successful get unload list",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				unloads := []export.Unload{
					{
						ID:        1,
						Author:    "user1",
						Indicator: export.IndicatorContractDiff,
						Status:    export.UnloadStatusCompleted,
					},
					{
						ID:        2,
						Author:    "user2",
						Indicator: export.IndicatorDumpingContracts,
						Status:    export.UnloadStatusInProgress,
					},
				}
				repo.GetUnloadListMock.Expect(t.Context(), export.AccessScope{}).Return(unloads, nil)
				return repo
			},
			wantUnloads: []export.Unload{
				{
					ID:        1,
					Author:    "user1",
					Indicator: export.IndicatorContractDiff,
					Status:    export.UnloadStatusCompleted,
				},
				{
					ID:        2,
					Author:    "user2",
					Indicator: export.IndicatorDumpingContracts,
					Status:    export.UnloadStatusInProgress,
				},
			},
			wantErr: assert.NoError,
		},
		{
			name: "repository error",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUnloadListMock.Expect(t.Context(), export.AccessScope{}).
					Return(nil, errors.New("database error"))
				return repo
			},
			wantUnloads: nil,
			wantErr:     assert.Error,
		},
		{
			name: "empty unload list",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUnloadListMock.Expect(t.Context(), export.AccessScope{}).
					Return([]export.Unload{}, nil)
				return repo
			},
			wantUnloads: []export.Unload{},
			wantErr:     assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)

			// Create other mocks
			s3Mock := mocks.NewS3Mock(mc)
			telegramService := mocks.NewTelegramServiceMock(mc)

			service := unload_excel.NewUnloadExcelService(
				repo,
				nil, // contractDiff
				nil, // customerSupplierPair
				nil, // problematicContracts
				nil, // dumpingContracts
				nil, // minimalDumpingContracts
				nil, // frequentCobidders
				nil, // anomalousPrices
				nil, // contractFragmentation
				nil, // suspiciousContracts
				nil, // contract
				s3Mock,
				config.ObjectStorage{},
				telegramService,
				"test-secret",
			)

			gotUnloads, err := service.GetUnloadList(tt.args.ctx, export.AccessScope{})

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantUnloads, gotUnloads)
		})
	}
}

func TestService_GetUnloadListByLogin(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx   context.Context
		login string
	}

	tests := []struct {
		name        string
		args        args
		prepare     func(mc *minimock.Controller) *mocks.RepositoryMock
		wantUnloads []export.Unload
		wantErr     assert.ErrorAssertionFunc
	}{
		{
			name: "successful get unload list by login",
			args: args{
				ctx:   t.Context(),
				login: "testuser",
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				unloads := []export.Unload{
					{
						ID:        1,
						Author:    "testuser",
						Indicator: export.IndicatorContractDiff,
						Status:    export.UnloadStatusCompleted,
					},
				}
				repo.GetUnloadListByLoginMock.Expect(t.Context(), "testuser", export.AccessScope{}).
					Return(unloads, nil)
				return repo
			},
			wantUnloads: []export.Unload{
				{
					ID:        1,
					Author:    "testuser",
					Indicator: export.IndicatorContractDiff,
					Status:    export.UnloadStatusCompleted,
				},
			},
			wantErr: assert.NoError,
		},
		{
			name: "repository error",
			args: args{
				ctx:   t.Context(),
				login: "testuser",
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUnloadListByLoginMock.Expect(t.Context(), "testuser", export.AccessScope{}).
					Return(nil, errors.New("database error"))
				return repo
			},
			wantUnloads: nil,
			wantErr:     assert.Error,
		},
		{
			name: "empty result for user with no unloads",
			args: args{
				ctx:   t.Context(),
				login: "newuser",
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUnloadListByLoginMock.Expect(t.Context(), "newuser", export.AccessScope{}).
					Return([]export.Unload{}, nil)
				return repo
			},
			wantUnloads: []export.Unload{},
			wantErr:     assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)

			// Create other mocks
			s3Mock := mocks.NewS3Mock(mc)
			telegramService := mocks.NewTelegramServiceMock(mc)

			service := unload_excel.NewUnloadExcelService(
				repo,
				nil, // contractDiff
				nil, // customerSupplierPair
				nil, // problematicContracts
				nil, // dumpingContracts
				nil, // minimalDumpingContracts
				nil, // frequentCobidders
				nil, // anomalousPrices
				nil, // contractFragmentation
				nil, // suspiciousContracts
				nil, // contract
				s3Mock,
				config.ObjectStorage{},
				telegramService,
				"test-secret",
			)

			gotUnloads, err := service.GetUnloadListByLogin(tt.args.ctx, tt.args.login, export.AccessScope{})

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantUnloads, gotUnloads)
		})
	}
}
