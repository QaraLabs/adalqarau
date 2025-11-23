package contract_diff_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_ProcessContractDiffs(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		cfg config.Config
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) *mocks.RepositoryMock
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful process contract diffs",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractDiffPercentageThreshold: 10.0,
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractDiffsMock.Expect(t.Context(), 10.0).Return(nil)
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "repository error",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractDiffPercentageThreshold: 15.0,
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractDiffsMock.Expect(t.Context(), 15.0).
					Return(errors.New("database error"))
				return repo
			},
			wantErr: assert.Error,
		},
		{
			name: "process with zero threshold",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractDiffPercentageThreshold: 0.0,
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractDiffsMock.Expect(t.Context(), 0.0).Return(nil)
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "process with high threshold",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractDiffPercentageThreshold: 100.0,
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractDiffsMock.Expect(t.Context(), 100.0).Return(nil)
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
			custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
			telegramService := mocks.NewTelegramServiceMock(mc)
			service := contract_diff.NewContractDiffService(repo, custRepo, telegramService)

			err := service.ProcessContractDiffs(tt.args.ctx, tt.args.cfg)

			tt.wantErr(t, err)
		})
	}
}
