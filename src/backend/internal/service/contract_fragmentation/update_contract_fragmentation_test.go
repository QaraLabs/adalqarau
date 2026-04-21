package contract_fragmentation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	contract_fragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
	"github.com/stretchr/testify/assert"
)

type repositoryMock struct {
	updateFunc func(ctx context.Context, updateRequest common.UpdateRequest) error
}

func (m *repositoryMock) GetContractFragmentations(
	context.Context,
	export.GetIndicatorFilter,
) ([]analysis.ContractFragmentation, error) {
	return nil, nil
}

func (m *repositoryMock) GetTotalContractFragmentationsCount(
	context.Context,
	export.GetIndicatorFilter,
) (int64, error) {
	return 0, nil
}

func (m *repositoryMock) GetContractFragmentationContracts(
	context.Context,
	[]int64,
	float64,
	float64,
) (map[int64][]analysis.ContractFragmentationContract, error) {
	return map[int64][]analysis.ContractFragmentationContract{}, nil
}

func (m *repositoryMock) ProcessContractFragmentations(
	context.Context,
	int,
	float64,
	float64,
) error {
	return nil
}

func (m *repositoryMock) GetAvailableYears(context.Context) ([]int32, error) {
	return nil, nil
}

func (m *repositoryMock) GetAvailableFaktTradeMethods(context.Context) ([]string, error) {
	return nil, nil
}

func (m *repositoryMock) UpdateContractFragmentation(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	if m.updateFunc == nil {
		return nil
	}
	return m.updateFunc(ctx, updateRequest)
}

func (m *repositoryMock) GetLastProcessedID(context.Context, string) (int64, error) {
	return 0, nil
}

func (m *repositoryMock) UpdateLastProcessedID(context.Context, string, int64) error {
	return nil
}

func (m *repositoryMock) GetMaxContractID(context.Context) (int64, error) {
	return 0, nil
}

func (m *repositoryMock) GetLastUpdatedAt(context.Context) (*time.Time, error) {
	zero := time.Time{}
	return &zero, nil
}

type customerSupplierRepositoryMock struct{}

func (m *customerSupplierRepositoryMock) GetCompanyByBIN(
	context.Context,
	string,
) (*company.Company, error) {
	return &company.Company{}, nil
}

func (m *customerSupplierRepositoryMock) GetCompaniesByBINs(
	context.Context,
	[]string,
) (map[string]*company.Company, error) {
	return map[string]*company.Company{}, nil
}

type telegramServiceMock struct {
	notifyFunc func(ctx context.Context, updateReq common.UpdateRequest) error
}

func (m *telegramServiceMock) NotifyCloseIndicator(
	ctx context.Context,
	updateReq common.UpdateRequest,
) error {
	if m.notifyFunc == nil {
		return nil
	}
	return m.notifyFunc(ctx, updateReq)
}

type configRepositoryMock struct{}

func (m *configRepositoryMock) GetBusinessConfig(
	context.Context,
) (serviceconfig.BusinessConfig, error) {
	return serviceconfig.DefaultBusinessConfig(), nil
}

func TestService_UpdateContractFragmentation(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx           context.Context
		updateRequest common.UpdateRequest
	}

	tests := []struct {
		name    string
		args    args
		prepare func() (*repositoryMock, *telegramServiceMock)
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful update",
			args: args{
				ctx: t.Context(),
				updateRequest: common.UpdateRequest{
					IndicatorID: 123,
					Status:      common.Done,
					Reason:      lo.ToPtr("Resolved issue"),
				},
			},
			prepare: func() (*repositoryMock, *telegramServiceMock) {
				repo := &repositoryMock{
					updateFunc: func(context.Context, common.UpdateRequest) error {
						return nil
					},
				}
				telegramService := &telegramServiceMock{
					notifyFunc: func(context.Context, common.UpdateRequest) error {
						return nil
					},
				}
				return repo, telegramService
			},
			wantErr: assert.NoError,
		},
		{
			name: "repository error",
			args: args{
				ctx: t.Context(),
				updateRequest: common.UpdateRequest{
					IndicatorID: 321,
					Status:      common.Done,
					Reason:      lo.ToPtr("Test"),
				},
			},
			prepare: func() (*repositoryMock, *telegramServiceMock) {
				repo := &repositoryMock{
					updateFunc: func(context.Context, common.UpdateRequest) error {
						return errors.New("database error")
					},
				}
				return repo, &telegramServiceMock{}
			},
			wantErr: assert.Error,
		},
		{
			name: "telegram error",
			args: args{
				ctx: t.Context(),
				updateRequest: common.UpdateRequest{
					IndicatorID: 555,
					Status:      common.Done,
					Reason:      lo.ToPtr("Test"),
				},
			},
			prepare: func() (*repositoryMock, *telegramServiceMock) {
				repo := &repositoryMock{
					updateFunc: func(context.Context, common.UpdateRequest) error {
						return nil
					},
				}
				telegramService := &telegramServiceMock{
					notifyFunc: func(context.Context, common.UpdateRequest) error {
						return errors.New("telegram error")
					},
				}
				return repo, telegramService
			},
			wantErr: assert.Error,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo, telegramService := tt.prepare()
			service := contract_fragmentation.NewContractFragmentationService(
				repo,
				&customerSupplierRepositoryMock{},
				&configRepositoryMock{},
				telegramService,
				nil,
			)

			err := service.UpdateContractFragmentation(tt.args.ctx, tt.args.updateRequest)
			tt.wantErr(t, err)
		})
	}
}
