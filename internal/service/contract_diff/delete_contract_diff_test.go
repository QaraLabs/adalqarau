package contract_diff

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/service/contract_diff/mocks"
	"github.com/stretchr/testify/assert"
)

func TestService_DeleteContractDiff(t *testing.T) {
	mockRepo := mocks.NewRepositoryMock(t)

	service := NewContractDiffService(mockRepo, nil)

	tests := []struct {
		name           string
		contractDiffID int64
		mockSetup      func()
		expectErr      bool
		expectedErrMsg string
	}{
		{
			name:           "Successful deletion",
			contractDiffID: 123,
			mockSetup: func() {
				mockRepo.DeleteContractDiffMock.Expect(context.Background(), int64(123)).Return(nil)
			},
			expectErr: false,
		},
		{
			name:           "Deletion failure",
			contractDiffID: 456,
			mockSetup: func() {
				mockRepo.DeleteContractDiffMock.Expect(context.Background(), int64(456)).Return(errors.New("deletion failed"))
			},
			expectErr:      true,
			expectedErrMsg: "deletion failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			err := service.DeleteContractDiff(context.Background(), tt.contractDiffID)

			if tt.expectErr {
				assert.Error(t, err)
				assert.EqualError(t, err, tt.expectedErrMsg)
			} else {
				assert.NoError(t, err)
			}

		})
	}
}
