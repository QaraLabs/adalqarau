package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	custsupp "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_ProcessContractsForPairs(t *testing.T) {
	t.Parallel()

	defaultConfig := serviceconfig.DefaultBusinessConfig()

	tests := []struct {
		name    string
		prepare func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock)
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful process contracts for pairs",
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				configRepo := mocks.NewConfigRepositoryMock(mc)
				configRepo.GetBusinessConfigMock.Return(defaultConfig, nil)
				repo.ProcessContractsForPairsMock.Set(
					func(_ context.Context, threshold float64, minCount int) error {
						assert.InDelta(
							t,
							defaultConfig.CustomerSupplierPairsThreshold,
							threshold,
							0.0001,
						)
						assert.Equal(t, defaultConfig.CustomerSupplierPairsMinCount, minCount)
						return nil
					},
				)
				return repo, configRepo
			},
			wantErr: assert.NoError,
		},
		{
			name: "repository error",
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.ConfigRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				configRepo := mocks.NewConfigRepositoryMock(mc)
				configRepo.GetBusinessConfigMock.Return(defaultConfig, nil)
				repo.ProcessContractsForPairsMock.Set(
					func(_ context.Context, threshold float64, minCount int) error {
						assert.InDelta(
							t,
							defaultConfig.CustomerSupplierPairsThreshold,
							threshold,
							0.0001,
						)
						assert.Equal(t, defaultConfig.CustomerSupplierPairsMinCount, minCount)
						return errors.New("database error")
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
			service := custsupp.NewCustomerSupplierPairService(
				repo,
				custRepo,
				configRepo,
				telegramService,
				nil,
			)

			err := service.ProcessContractsForPairs(t.Context())

			tt.wantErr(t, err)
		})
	}
}
