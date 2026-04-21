package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	custsupp "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_UpdateCustomerSupplierPair(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx     context.Context
		request common.UpdateRequest
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock)
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful update customer supplier pair",
			args: args{
				ctx: t.Context(),
				request: common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Login:       "testuser",
					Indicator:   export.IndicatorCustomerSupplierPairs,
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock) {
				repo := mocks.NewRepositoryMock(mc)
				telegramService := mocks.NewTelegramServiceMock(mc)

				updateReq := common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Login:       "testuser",
					Indicator:   export.IndicatorCustomerSupplierPairs,
				}

				repo.UpdateCustomerSupplierPairMock.Expect(t.Context(), updateReq).Return(nil)
				telegramService.NotifyCloseIndicatorMock.Expect(t.Context(), updateReq).Return(nil)

				return repo, telegramService
			},
			wantErr: assert.NoError,
		},
		{
			name: "repository error on update",
			args: args{
				ctx: t.Context(),
				request: common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Login:       "testuser",
					Indicator:   export.IndicatorCustomerSupplierPairs,
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock) {
				repo := mocks.NewRepositoryMock(mc)
				telegramService := mocks.NewTelegramServiceMock(mc)

				updateReq := common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Login:       "testuser",
					Indicator:   export.IndicatorCustomerSupplierPairs,
				}

				repo.UpdateCustomerSupplierPairMock.Expect(t.Context(), updateReq).
					Return(errors.New("database error"))

				return repo, telegramService
			},
			wantErr: assert.Error,
		},
		{
			name: "telegram notification error",
			args: args{
				ctx: t.Context(),
				request: common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Login:       "testuser",
					Indicator:   export.IndicatorCustomerSupplierPairs,
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock) {
				repo := mocks.NewRepositoryMock(mc)
				telegramService := mocks.NewTelegramServiceMock(mc)

				updateReq := common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Login:       "testuser",
					Indicator:   export.IndicatorCustomerSupplierPairs,
				}

				repo.UpdateCustomerSupplierPairMock.Expect(t.Context(), updateReq).Return(nil)
				telegramService.NotifyCloseIndicatorMock.Expect(t.Context(), updateReq).
					Return(errors.New("telegram error"))

				return repo, telegramService
			},
			wantErr: assert.Error,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo, telegramService := tt.prepare(mc)
			custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
			configRepo := mocks.NewConfigRepositoryMock(mc)
			service := custsupp.NewCustomerSupplierPairService(
				repo,
				custRepo,
				configRepo,
				telegramService,
				nil,
			)

			err := service.UpdateCustomerSupplierPair(tt.args.ctx, tt.args.request)

			tt.wantErr(t, err)
		})
	}
}
