package super_dumping_test

import (
	"context"
	"errors"
	"testing"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	dumping_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_UpdateDumpingContract(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx           context.Context
		updateRequest common.UpdateRequest
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock)
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful update dumping contract",
			args: args{
				ctx: t.Context(),
				updateRequest: common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Reason:      lo.ToPtr("Resolved"),
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock) {
				repo := mocks.NewRepositoryMock(mc)
				telegramService := mocks.NewTelegramServiceMock(mc)

				updateReq := common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Reason:      lo.ToPtr("Resolved"),
				}

				repo.UpdateDumpingContractMock.Expect(t.Context(), updateReq).Return(nil)
				telegramService.NotifyCloseIndicatorMock.Expect(t.Context(), updateReq).Return(nil)

				return repo, telegramService
			},
			wantErr: assert.NoError,
		},
		{
			name: "repository error on update",
			args: args{
				ctx: t.Context(),
				updateRequest: common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Reason:      lo.ToPtr("Test"),
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock) {
				repo := mocks.NewRepositoryMock(mc)
				telegramService := mocks.NewTelegramServiceMock(mc)

				updateReq := common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Reason:      lo.ToPtr("Test"),
				}

				repo.UpdateDumpingContractMock.Expect(t.Context(), updateReq).
					Return(errors.New("database error"))

				return repo, telegramService
			},
			wantErr: assert.Error,
		},
		{
			name: "telegram notification error",
			args: args{
				ctx: t.Context(),
				updateRequest: common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Reason:      lo.ToPtr("Test"),
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock) {
				repo := mocks.NewRepositoryMock(mc)
				telegramService := mocks.NewTelegramServiceMock(mc)

				updateReq := common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Reason:      lo.ToPtr("Test"),
				}

				repo.UpdateDumpingContractMock.Expect(t.Context(), updateReq).Return(nil)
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
			configRepo.GetBusinessConfigMock.Optional().Return(serviceconfig.BusinessConfig{
				DumpingPercentageThreshold: 10.0,
			}, nil)
			service := dumping_contracts.NewDumpingContractsService(
				repo,
				custRepo,
				configRepo,
				telegramService,
				nil,
			)

			err := service.UpdateDumpingContract(tt.args.ctx, tt.args.updateRequest)

			tt.wantErr(t, err)
		})
	}
}
