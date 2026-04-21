package super_dumping_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	dumping_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_ProcessDumpingContracts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		prepare func(mc *minimock.Controller) *mocks.RepositoryMock
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful process dumping contracts",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessDumpingContractsMock.Set(
					func(_ context.Context, percentageThreshold, sumThreshold float64) error {
						assert.InDelta(t, 10.0, percentageThreshold, 0.0001)
						assert.InDelta(t, 10000000.0, sumThreshold, 0.0001)
						return nil
					},
				)
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "repository error",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessDumpingContractsMock.Set(
					func(_ context.Context, percentageThreshold, sumThreshold float64) error {
						assert.InDelta(t, 10.0, percentageThreshold, 0.0001)
						assert.InDelta(t, 10000000.0, sumThreshold, 0.0001)
						return errors.New("database error")
					},
				)
				return repo
			},
			wantErr: assert.Error,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)
			custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
			telegramService := mocks.NewTelegramServiceMock(mc)
			configRepo := mocks.NewConfigRepositoryMock(mc)
			configRepo.GetBusinessConfigMock.Return(serviceconfig.BusinessConfig{
				DumpingPercentageThreshold: 10.0,
				IndicatorSumThreshold:      10000000.0,
			}, nil)
			service := dumping_contracts.NewDumpingContractsService(
				repo,
				custRepo,
				configRepo,
				telegramService,
				nil,
			)

			err := service.ProcessDumpingContracts(t.Context())

			tt.wantErr(t, err)
		})
	}
}
