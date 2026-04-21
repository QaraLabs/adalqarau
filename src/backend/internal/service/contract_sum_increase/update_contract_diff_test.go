package contract_sum_increase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	contract_diff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_UpdateContractDiff(t *testing.T) {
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
			name: "successful update contract diff",
			args: args{
				ctx: t.Context(),
				updateRequest: common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Reason:      lo.ToPtr("Resolved issue"),
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock) {
				repo := mocks.NewRepositoryMock(mc)
				telegramService := mocks.NewTelegramServiceMock(mc)

				updateReq := common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Reason:      lo.ToPtr("Resolved issue"),
				}

				repo.UpdateContractDiffMock.Expect(t.Context(), updateReq).Return(nil)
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

				repo.UpdateContractDiffMock.Expect(t.Context(), updateReq).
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

				repo.UpdateContractDiffMock.Expect(t.Context(), updateReq).Return(nil)
				telegramService.NotifyCloseIndicatorMock.Expect(t.Context(), updateReq).
					Return(errors.New("telegram error"))

				return repo, telegramService
			},
			wantErr: assert.Error,
		},
		{
			name: "update with open status",
			args: args{
				ctx: t.Context(),
				updateRequest: common.UpdateRequest{
					IndicatorID: 456,
					Status:      common.InReview,
					Reason:      lo.ToPtr("Reopening case"),
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock) {
				repo := mocks.NewRepositoryMock(mc)
				telegramService := mocks.NewTelegramServiceMock(mc)

				updateReq := common.UpdateRequest{
					IndicatorID: 456,
					Status:      common.InReview,
					Reason:      lo.ToPtr("Reopening case"),
				}

				repo.UpdateContractDiffMock.Expect(t.Context(), updateReq).Return(nil)
				telegramService.NotifyCloseIndicatorMock.Expect(t.Context(), updateReq).Return(nil)

				return repo, telegramService
			},
			wantErr: assert.NoError,
		},
		{
			name: "update with empty comment",
			args: args{
				ctx: t.Context(),
				updateRequest: common.UpdateRequest{
					IndicatorID: 789,
					Status:      common.Done,
					Reason:      nil,
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.TelegramServiceMock) {
				repo := mocks.NewRepositoryMock(mc)
				telegramService := mocks.NewTelegramServiceMock(mc)

				updateReq := common.UpdateRequest{
					IndicatorID: 789,
					Status:      common.Done,
					Reason:      nil,
				}

				repo.UpdateContractDiffMock.Expect(t.Context(), updateReq).Return(nil)
				telegramService.NotifyCloseIndicatorMock.Expect(t.Context(), updateReq).Return(nil)

				return repo, telegramService
			},
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo, telegramService := tt.prepare(mc)
			custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
			configRepo := mocks.NewConfigRepositoryMock(mc)
			service := contract_diff.NewContractDiffService(
				repo,
				custRepo,
				configRepo,
				telegramService,
				nil,
			)

			err := service.UpdateContractDiff(tt.args.ctx, tt.args.updateRequest)

			tt.wantErr(t, err)
		})
	}
}
