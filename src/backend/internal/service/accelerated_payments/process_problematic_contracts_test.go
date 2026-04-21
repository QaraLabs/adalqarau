package accelerated_payments_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	problematic_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_ProcessProblematicContracts(t *testing.T) {
	t.Parallel()

	defaultConfig := serviceconfig.DefaultBusinessConfig()

	tests := []struct {
		name    string
		prepare func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock)
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful process problematic contracts",
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				configRepo := mocks.NewConfigRepositoryMock(mc)
				configRepo.GetBusinessConfigMock.Return(defaultConfig, nil)
				repo.ProcessProblematicContractsMock.Set(
					func(_ context.Context, paymentDays int, sumThreshold float64) error {
						assert.Equal(t, defaultConfig.ProblematicContractsPaymentDays, paymentDays)
						assert.InDelta(t, defaultConfig.IndicatorSumThreshold, sumThreshold, 0.01)
						return nil
					},
				)
				return repo, configRepo
			},
			wantErr: assert.NoError,
		},
		{
			name: "process contracts error",
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				configRepo := mocks.NewConfigRepositoryMock(mc)
				configRepo.GetBusinessConfigMock.Return(defaultConfig, nil)
				repo.ProcessProblematicContractsMock.Set(
					func(_ context.Context, paymentDays int, sumThreshold float64) error {
						assert.Equal(t, defaultConfig.ProblematicContractsPaymentDays, paymentDays)
						assert.InDelta(t, defaultConfig.IndicatorSumThreshold, sumThreshold, 0.01)
						return errors.New("process error")
					},
				)
				return repo, configRepo
			},
			wantErr: assert.Error,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo, configRepo := tt.prepare(mc)
			custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
			telegramService := mocks.NewTelegramServiceMock(mc)
			service := problematic_contracts.NewProblematicContractService(
				repo,
				custRepo,
				configRepo,
				telegramService,
				nil,
			)

			err := service.ProcessProblematicContracts(t.Context())

			tt.wantErr(t, err)
		})
	}
}
