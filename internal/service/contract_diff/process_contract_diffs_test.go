package contract_diff_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/serviceconfig"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_ProcessContractDiffs(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx       context.Context
		threshold float64
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller, threshold float64) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock)
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful process contract diffs",
			args: args{
				ctx:       t.Context(),
				threshold: 10.0,
			},
			prepare: func(mc *minimock.Controller, threshold float64) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractDiffsMock.Expect(t.Context(), threshold).Return(nil)
				configRepo := mocks.NewConfigRepositoryMock(mc)
				configRepo.GetBusinessConfigMock.Return(serviceconfig.BusinessConfig{
					ContractDiffPercentageThreshold: threshold,
				}, nil)
				return repo, configRepo
			},
			wantErr: assert.NoError,
		},
		{
			name: "repository error",
			args: args{
				ctx:       t.Context(),
				threshold: 15.0,
			},
			prepare: func(mc *minimock.Controller, threshold float64) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractDiffsMock.Expect(t.Context(), threshold).
					Return(errors.New("database error"))
				configRepo := mocks.NewConfigRepositoryMock(mc)
				configRepo.GetBusinessConfigMock.Return(serviceconfig.BusinessConfig{
					ContractDiffPercentageThreshold: threshold,
				}, nil)
				return repo, configRepo
			},
			wantErr: assert.Error,
		},
		{
			name: "process with zero threshold",
			args: args{
				ctx:       t.Context(),
				threshold: 0.0,
			},
			prepare: func(mc *minimock.Controller, threshold float64) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractDiffsMock.Expect(t.Context(), threshold).Return(nil)
				configRepo := mocks.NewConfigRepositoryMock(mc)
				configRepo.GetBusinessConfigMock.Return(serviceconfig.BusinessConfig{
					ContractDiffPercentageThreshold: threshold,
				}, nil)
				return repo, configRepo
			},
			wantErr: assert.NoError,
		},
		{
			name: "process with high threshold",
			args: args{
				ctx:       t.Context(),
				threshold: 100.0,
			},
			prepare: func(mc *minimock.Controller, threshold float64) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractDiffsMock.Expect(t.Context(), threshold).Return(nil)
				configRepo := mocks.NewConfigRepositoryMock(mc)
				configRepo.GetBusinessConfigMock.Return(serviceconfig.BusinessConfig{
					ContractDiffPercentageThreshold: threshold,
				}, nil)
				return repo, configRepo
			},
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo, configRepo := tt.prepare(mc, tt.args.threshold)
			custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
			telegramService := mocks.NewTelegramServiceMock(mc)
			service := contract_diff.NewContractDiffService(
				repo,
				custRepo,
				configRepo,
				telegramService,
			)

			err := service.ProcessContractDiffs(tt.args.ctx)

			tt.wantErr(t, err)
		})
	}
}
