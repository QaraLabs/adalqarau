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

func TestService_CancelUnload(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx      context.Context
		unloadID int64
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) *mocks.RepositoryMock
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful cancel unload",
			args: args{
				ctx:      t.Context(),
				unloadID: 123,
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.CancelUnloadMock.Expect(t.Context(), int64(123), export.AccessScope{}).Return(nil)
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "repository error on cancel",
			args: args{
				ctx:      t.Context(),
				unloadID: 123,
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.CancelUnloadMock.Expect(t.Context(), int64(123), export.AccessScope{}).
					Return(errors.New("database error"))
				return repo
			},
			wantErr: assert.Error,
		},
		{
			name: "cancel unload with different ID",
			args: args{
				ctx:      t.Context(),
				unloadID: 456,
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.CancelUnloadMock.Expect(t.Context(), int64(456), export.AccessScope{}).Return(nil)
				return repo
			},
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)

			// Create other mocks (they won't be used in this test)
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

			err := service.CancelUnload(tt.args.ctx, tt.args.unloadID, export.AccessScope{})

			tt.wantErr(t, err)
		})
	}
}
