package contract_diff

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff/mocks"
	"github.com/stretchr/testify/assert"
)

func TestService_GetContractDiffs(t *testing.T) {
	mockRepo := mocks.NewRepositoryMock(t)
	mockCustomerSupplierRepo := mocks.NewCustomerSupplierRepositoryMock(t)
	service := NewContractDiffService(mockRepo, mockCustomerSupplierRepo)

	tests := []struct {
		name           string
		filter         models.GetIndicatorFilter
		mockSetup      func()
		expectErr      bool
		expectedErrMsg string
	}{
		{
			name:   "Successful contract diffs retrieval and enrichment",
			filter: models.GetIndicatorFilter{},
			mockSetup: func() {
				mockRepo.GetContractDiffsMock.Expect(context.Background(), models.GetIndicatorFilter{}).
					Return([]models.ContractDiff{
						{
							ID:            1,
							SupplierBIN:   "123456",
							CustomerBIN:   "654321",
							ContractCount: 10,
						},
					}, nil)

				mockRepo.GetTotalContractDiffsCountMock.Expect(context.Background(), models.GetIndicatorFilter{}).Return(int64(1), nil)

				mockCustomerSupplierRepo.GetSuppliersByBINsMock.Expect(context.Background(), []string{"123456"}).
					Return(map[string]*models.Supplier{
						"123456": {
							BIN:    "123456",
							NameRu: "Supplier123",
						},
					}, nil)

				mockCustomerSupplierRepo.GetCustomersByBINsMock.Expect(context.Background(), []string{"654321"}).
					Return(map[string]*models.Customer{
						"654321": {
							BIN:    "654321",
							NameRu: "Customer654",
						},
					}, nil)
			},
			expectErr: false,
		},
		{
			name:   "Error fetching contract diffs",
			filter: models.GetIndicatorFilter{},
			mockSetup: func() {
				mockRepo.GetContractDiffsMock.Expect(context.Background(), models.GetIndicatorFilter{}).
					Return(nil, errors.New("failed to fetch contract diffs"))
			},
			expectErr:      true,
			expectedErrMsg: "failed to fetch contract diffs",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			contractDiffs, totalCount, err := service.GetContractDiffs(context.Background(), tt.filter)

			if tt.expectErr {
				assert.Error(t, err)
				assert.EqualError(t, err, tt.expectedErrMsg)
				assert.Nil(t, contractDiffs)
				assert.Equal(t, 0, totalCount)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, contractDiffs)
				assert.Equal(t, 1, totalCount)

				// Verify enriched data
				assert.Equal(t, "Supplier123", contractDiffs[0].Supplier.NameRu)
				assert.Equal(t, "Customer654", contractDiffs[0].Customer.NameRu)
			}
		})
	}
}

func TestService_GetContractDiffsByRootContractId(t *testing.T) {
	mockRepo := mocks.NewRepositoryMock(t)
	mockCustomerSupplierRepo := mocks.NewCustomerSupplierRepositoryMock(t)
	service := NewContractDiffService(mockRepo, mockCustomerSupplierRepo)

	tests := []struct {
		name           string
		rootContractId int64
		mockSetup      func()
		expectErr      bool
		expectedErrMsg string
	}{
		{
			name:           "Successful retrieval by root contract ID",
			rootContractId: 1,
			mockSetup: func() {
				mockRepo.GetContractDiffByRootIdMock.Expect(context.Background(), int64(1)).
					Return(&models.ContractDiff{
						ID:            1,
						SupplierBIN:   "123456",
						CustomerBIN:   "654321",
						ContractCount: 5,
					}, nil)

				mockRepo.GetContractsByRootIdMock.Expect(context.Background(), int64(1)).
					Return([]models.Contract{
						{ID: 101}, {ID: 102},
					}, nil)

				mockCustomerSupplierRepo.GetSupplierByBINMock.Expect(context.Background(), "123456").
					Return(&models.Supplier{BIN: "123456", NameRu: "Supplier123"}, nil)

				mockCustomerSupplierRepo.GetCustomerByBINMock.Expect(context.Background(), "654321").
					Return(&models.Customer{BIN: "654321", NameRu: "Customer654"}, nil)
			},
			expectErr: false,
		},
		{
			name:           "Error fetching ContractDiff by root contract ID",
			rootContractId: 2,
			mockSetup: func() {
				mockRepo.GetContractDiffByRootIdMock.Expect(context.Background(), int64(2)).
					Return(nil, errors.New("failed to fetch contract diff"))
			},
			expectErr:      true,
			expectedErrMsg: "failed to fetch contract diff",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			contractDiff, contracts, err := service.GetContractDiffsByRootContractId(context.Background(), tt.rootContractId)

			if tt.expectErr {
				assert.Error(t, err)
				assert.EqualError(t, err, tt.expectedErrMsg)
				assert.Nil(t, contractDiff)
				assert.Nil(t, contracts)
			} else {
				assert.NoError(t, err)

				// Verify contract diff data
				assert.NotNil(t, contractDiff)
				assert.Equal(t, "Supplier123", contractDiff.Supplier.NameRu)
				assert.Equal(t, "Customer654", contractDiff.Customer.NameRu)

				// Verify associated contracts
				assert.Len(t, contracts, 2)
				assert.Equal(t, int64(101), contracts[0].ID)
				assert.Equal(t, int64(102), contracts[1].ID)
			}
		})
	}
}
