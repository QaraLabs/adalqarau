package contract_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/model/company"
	contractmodel "github.com/DACA-Project/daca-api/internal/model/contract"
	"github.com/DACA-Project/daca-api/internal/model/serviceconfig"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
)

func TestService_SaveContracts(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx       context.Context
		cfg       config.Config
		contracts []contractmodel.Contract
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) *mocks.RepositoryMock
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful save of contracts above threshold",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractSumThreshold:   100000.0,
						SaveContractsBatchSize: 10,
					},
				},
				contracts: []contractmodel.Contract{
					{
						ID:          1,
						ContractSum: 150000.0,
						FaktSum:     0,
						RegionID:    1,
						Supplier: company.Company{
							BIN:                 "123456789012",
							NameRu:              "Supplier Inc",
							MarkNationalCompany: 0,
							Qvazi:               0,
							Organizer:           0,
						},
						Customer: company.Company{
							BIN:    "987654321098",
							NameRu: "Customer Corp",
						},
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAllRegionsMock.Return(nil, nil)
				repo.WithTxMock.Set(func(_ context.Context, fn func(tx pgx.Tx) error) error {
					return fn(nil)
				})
				repo.InsertContractsTxMock.Return(nil)
				repo.InsertCompaniesTxMock.Return(nil)
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "filters out contracts below threshold",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractSumThreshold:   100000.0,
						SaveContractsBatchSize: 10,
					},
				},
				contracts: []contractmodel.Contract{
					{
						ID:          1,
						ContractSum: 50000.0, // Below threshold
						FaktSum:     0,
						Supplier: company.Company{
							MarkNationalCompany: 0,
							Qvazi:               0,
							Organizer:           0,
						},
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAllRegionsMock.Return(nil, nil)
				// No insert should happen as contract is filtered out
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "filters out contracts with invalid supplier (national company)",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractSumThreshold:   100000.0,
						SaveContractsBatchSize: 10,
					},
				},
				contracts: []contractmodel.Contract{
					{
						ID:          1,
						ContractSum: 150000.0,
						FaktSum:     0,
						Supplier: company.Company{
							MarkNationalCompany: 1, // Invalid
							Qvazi:               0,
							Organizer:           0,
						},
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAllRegionsMock.Return(nil, nil)
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "filters out contracts with invalid supplier (qvazi)",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractSumThreshold:   100000.0,
						SaveContractsBatchSize: 10,
					},
				},
				contracts: []contractmodel.Contract{
					{
						ID:          1,
						ContractSum: 150000.0,
						FaktSum:     0,
						Supplier: company.Company{
							MarkNationalCompany: 0,
							Qvazi:               1, // Invalid
							Organizer:           0,
						},
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAllRegionsMock.Return(nil, nil)
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "filters out contracts with invalid supplier (organizer)",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractSumThreshold:   100000.0,
						SaveContractsBatchSize: 10,
					},
				},
				contracts: []contractmodel.Contract{
					{
						ID:          1,
						ContractSum: 150000.0,
						FaktSum:     0,
						Supplier: company.Company{
							MarkNationalCompany: 0,
							Qvazi:               0,
							Organizer:           1, // Invalid
						},
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAllRegionsMock.Return(nil, nil)
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "accepts contract with faktsum above threshold even if contractsum is below",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractSumThreshold:   100000.0,
						SaveContractsBatchSize: 10,
					},
				},
				contracts: []contractmodel.Contract{
					{
						ID:          1,
						ContractSum: 50000.0,  // Below threshold
						FaktSum:     150000.0, // Above threshold
						Supplier: company.Company{
							MarkNationalCompany: 0,
							Qvazi:               0,
							Organizer:           0,
						},
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAllRegionsMock.Return(nil, nil)
				repo.WithTxMock.Set(func(_ context.Context, fn func(tx pgx.Tx) error) error {
					return fn(nil)
				})
				repo.InsertContractsTxMock.Return(nil)
				repo.InsertCompaniesTxMock.Return(nil)
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "handles batch processing with multiple contracts",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractSumThreshold:   100000.0,
						SaveContractsBatchSize: 2, // Small batch size for testing
					},
				},
				contracts: []contractmodel.Contract{
					{
						ID:          1,
						ContractSum: 150000.0,
						Supplier: company.Company{
							MarkNationalCompany: 0,
							Qvazi:               0,
							Organizer:           0,
						},
					},
					{
						ID:          2,
						ContractSum: 200000.0,
						Supplier: company.Company{
							MarkNationalCompany: 0,
							Qvazi:               0,
							Organizer:           0,
						},
					},
					{
						ID:          3,
						ContractSum: 250000.0,
						Supplier: company.Company{
							MarkNationalCompany: 0,
							Qvazi:               0,
							Organizer:           0,
						},
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAllRegionsMock.Return(nil, nil)
				repo.WithTxMock.Set(func(_ context.Context, fn func(tx pgx.Tx) error) error {
					return fn(nil)
				})
				repo.InsertContractsTxMock.Return(nil)
				repo.InsertCompaniesTxMock.Return(nil)
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "handles transaction error",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractSumThreshold:   100000.0,
						SaveContractsBatchSize: 10,
					},
				},
				contracts: []contractmodel.Contract{
					{
						ID:          1,
						ContractSum: 150000.0,
						Supplier: company.Company{
							MarkNationalCompany: 0,
							Qvazi:               0,
							Organizer:           0,
						},
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAllRegionsMock.Return(nil, nil)
				repo.WithTxMock.Return(errors.New("transaction error"))
				return repo
			},
			wantErr: assert.Error,
		},
		{
			name: "handles contract insert error",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractSumThreshold:   100000.0,
						SaveContractsBatchSize: 10,
					},
				},
				contracts: []contractmodel.Contract{
					{
						ID:          1,
						ContractSum: 150000.0,
						Supplier: company.Company{
							MarkNationalCompany: 0,
							Qvazi:               0,
							Organizer:           0,
						},
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAllRegionsMock.Return(nil, nil)
				repo.WithTxMock.Set(func(_ context.Context, fn func(tx pgx.Tx) error) error {
					return fn(nil)
				})
				repo.InsertContractsTxMock.Return(errors.New("insert error"))
				return repo
			},
			wantErr: assert.Error,
		},
		{
			name: "saves contract with acts, payments, and plans",
			args: args{
				ctx: t.Context(),
				cfg: config.Config{
					Cron: config.ConfigCron{
						ContractSumThreshold:   100000.0,
						SaveContractsBatchSize: 10,
					},
				},
				contracts: []contractmodel.Contract{
					{
						ID:          1,
						ContractSum: 150000.0,
						Supplier: company.Company{
							MarkNationalCompany: 0,
							Qvazi:               0,
							Organizer:           0,
						},
						Acts: []contractmodel.Act{
							{TypeAct: 1},
						},
						ContractPayments: []contractmodel.Payment{
							{PaySum: 50000.0, PayDate: "2023-01-01"},
						},
						ContractUnits: []contractmodel.Unit{
							{
								Plans: &contractmodel.Plan{
									ID:     1,
									DescRu: "Test Plan",
								},
							},
						},
					},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAllRegionsMock.Return(nil, nil)
				repo.WithTxMock.Set(func(_ context.Context, fn func(tx pgx.Tx) error) error {
					return fn(nil)
				})
				repo.InsertContractsTxMock.Return(nil)
				repo.InsertActTxMock.Return(nil)
				repo.InsertContractPaymentTxMock.Return(nil)
				repo.InsertContractPlanTxMock.Return(nil)
				repo.InsertCompaniesTxMock.Return(nil)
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
			configRepo := mocks.NewConfigRepositoryMock(mc)
			configRepo.GetBusinessConfigMock.Return(serviceconfig.BusinessConfig{
				ContractSumThreshold:   tt.args.cfg.Cron.ContractSumThreshold,
				SaveContractsBatchSize: tt.args.cfg.Cron.SaveContractsBatchSize,
			}, nil)
			service := contract.NewContractService(repo, configRepo)

			err := service.SaveContracts(tt.args.ctx, tt.args.cfg, tt.args.contracts)

			tt.wantErr(t, err)
		})
	}
}
