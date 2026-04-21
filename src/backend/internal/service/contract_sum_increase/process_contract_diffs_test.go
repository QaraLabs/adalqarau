package contract_sum_increase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	contract_diff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_ProcessContractDiffs(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx                 context.Context
		percentageThreshold float64
		sumThreshold        float64
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller, percentageThreshold, sumThreshold float64) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock)
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful process contract diffs",
			args: args{
				ctx:                 t.Context(),
				percentageThreshold: 10.0,
				sumThreshold:        10000000.0,
			},
			prepare: func(mc *minimock.Controller, percentageThreshold, sumThreshold float64) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractDiffsMock.Expect(t.Context(), percentageThreshold, sumThreshold).
					Return(nil)
				configRepo := mocks.NewConfigRepositoryMock(mc)
				configRepo.GetBusinessConfigMock.Return(serviceconfig.BusinessConfig{
					ContractDiffPercentageThreshold: percentageThreshold,
					IndicatorSumThreshold:           sumThreshold,
				}, nil)
				return repo, configRepo
			},
			wantErr: assert.NoError,
		},
		{
			name: "repository error",
			args: args{
				ctx:                 t.Context(),
				percentageThreshold: 15.0,
				sumThreshold:        10000000.0,
			},
			prepare: func(mc *minimock.Controller, percentageThreshold, sumThreshold float64) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractDiffsMock.Expect(t.Context(), percentageThreshold, sumThreshold).
					Return(errors.New("database error"))
				configRepo := mocks.NewConfigRepositoryMock(mc)
				configRepo.GetBusinessConfigMock.Return(serviceconfig.BusinessConfig{
					ContractDiffPercentageThreshold: percentageThreshold,
					IndicatorSumThreshold:           sumThreshold,
				}, nil)
				return repo, configRepo
			},
			wantErr: assert.Error,
		},
		{
			name: "process with zero percentage threshold",
			args: args{
				ctx:                 t.Context(),
				percentageThreshold: 0.0,
				sumThreshold:        10000000.0,
			},
			prepare: func(mc *minimock.Controller, percentageThreshold, sumThreshold float64) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractDiffsMock.Expect(t.Context(), percentageThreshold, sumThreshold).
					Return(nil)
				configRepo := mocks.NewConfigRepositoryMock(mc)
				configRepo.GetBusinessConfigMock.Return(serviceconfig.BusinessConfig{
					ContractDiffPercentageThreshold: percentageThreshold,
					IndicatorSumThreshold:           sumThreshold,
				}, nil)
				return repo, configRepo
			},
			wantErr: assert.NoError,
		},
		{
			name: "process with high percentage threshold",
			args: args{
				ctx:                 t.Context(),
				percentageThreshold: 100.0,
				sumThreshold:        10000000.0,
			},
			prepare: func(mc *minimock.Controller, percentageThreshold, sumThreshold float64) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractDiffsMock.Expect(t.Context(), percentageThreshold, sumThreshold).
					Return(nil)
				configRepo := mocks.NewConfigRepositoryMock(mc)
				configRepo.GetBusinessConfigMock.Return(serviceconfig.BusinessConfig{
					ContractDiffPercentageThreshold: percentageThreshold,
					IndicatorSumThreshold:           sumThreshold,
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
			repo, configRepo := tt.prepare(mc, tt.args.percentageThreshold, tt.args.sumThreshold)
			custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
			telegramService := mocks.NewTelegramServiceMock(mc)
			service := contract_diff.NewContractDiffService(
				repo,
				custRepo,
				configRepo,
				telegramService,
				nil,
			)

			err := service.ProcessContractDiffs(tt.args.ctx)

			tt.wantErr(t, err)
		})
	}
}
