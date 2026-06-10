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

func TestService_CreateUnload(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx    context.Context
		unload export.Unload
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock)
		wantID  int64
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful create unload with telegram notification",
			args: args{
				ctx: t.Context(),
				unload: export.Unload{
					Author:    "testuser",
					Indicator: export.IndicatorContractDiff,
					Status:    export.UnloadStatusCreated,
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock) {
				repo := mocks.NewRepositoryMock(mc)
				telegramService := mocks.NewTelegramServiceMock(mc)

				repo.CreateUnloadMock.When(t.Context(), export.Unload{
					Author:    "testuser",
					Indicator: export.IndicatorContractDiff,
					Status:    export.UnloadStatusCreated,
				}).Then(int64(123), nil)

				telegramService.NotifyUnloadCreatedMock.Return(nil)

				return repo, telegramService
			},
			wantID:  123,
			wantErr: assert.NoError,
		},
		{
			name: "successful create unload even with telegram notification failure",
			args: args{
				ctx: t.Context(),
				unload: export.Unload{
					Author:    "testuser",
					Indicator: export.IndicatorContractDiff,
					Status:    export.UnloadStatusCreated,
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock) {
				repo := mocks.NewRepositoryMock(mc)
				telegramService := mocks.NewTelegramServiceMock(mc)

				repo.CreateUnloadMock.When(t.Context(), export.Unload{
					Author:    "testuser",
					Indicator: export.IndicatorContractDiff,
					Status:    export.UnloadStatusCreated,
				}).Then(int64(123), nil)

				// Telegram notification fails but doesn't affect create
				telegramService.NotifyUnloadCreatedMock.Return(errors.New("telegram error"))

				return repo, telegramService
			},
			wantID:  123,
			wantErr: assert.NoError,
		},
		{
			name: "repository error on create",
			args: args{
				ctx: t.Context(),
				unload: export.Unload{
					Author:    "testuser",
					Indicator: export.IndicatorContractDiff,
					Status:    export.UnloadStatusCreated,
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock) {
				repo := mocks.NewRepositoryMock(mc)
				telegramService := mocks.NewTelegramServiceMock(mc)

				repo.CreateUnloadMock.When(t.Context(), export.Unload{
					Author:    "testuser",
					Indicator: export.IndicatorContractDiff,
					Status:    export.UnloadStatusCreated,
				}).Then(int64(0), errors.New("database error"))

				return repo, telegramService
			},
			wantID:  0,
			wantErr: assert.Error,
		},
		{
			name: "create unload with different indicator",
			args: args{
				ctx: t.Context(),
				unload: export.Unload{
					Author:    "adminuser",
					Indicator: export.IndicatorDumpingContracts,
					Status:    export.UnloadStatusCreated,
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock) {
				repo := mocks.NewRepositoryMock(mc)
				telegramService := mocks.NewTelegramServiceMock(mc)

				repo.CreateUnloadMock.When(t.Context(), export.Unload{
					Author:    "adminuser",
					Indicator: export.IndicatorDumpingContracts,
					Status:    export.UnloadStatusCreated,
				}).Then(int64(456), nil)

				telegramService.NotifyUnloadCreatedMock.Return(nil)

				return repo, telegramService
			},
			wantID:  456,
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo, telegramService := tt.prepare(mc)

			// Create other mocks (they won't be used in this test)
			s3Mock := mocks.NewS3Mock(mc)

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
				config.Minio{},
				telegramService,
				"test-secret",
			)

			gotID, err := service.CreateUnload(tt.args.ctx, tt.args.unload)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantID, gotID)
		})
	}
}
