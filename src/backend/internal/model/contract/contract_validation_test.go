package contract_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContract_ValidateInvariants(t *testing.T) {
	tests := []struct {
		name      string
		contract  contract.Contract
		wantError bool
		reason    apperror.Reason
	}{
		{
			name: "valid contract",
			contract: contract.Contract{
				ID:                    1,
				ContractSum:           100000.0,
				FaktSum:               95000.0,
				RootID:                1,
				ParentID:              1,
				RefContractYearTypeID: 1,
				CustomerBIN:           "123456789012",
				SupplierBIN:           "123456789013",
				CrDate:                "2023-01-01",
				FinYear:               2023,
				RefContractStatusID:   1,
				RefSubjectTypeID:      1,
				RefContractTypeID:     1,
				RegionID:              int32(region.Almaty),
			},
			wantError: false,
		},
		{
			name: "negative contract sum",
			contract: contract.Contract{
				ID:                    1,
				ContractSum:           -100.0,
				FaktSum:               95000.0,
				RootID:                1,
				ParentID:              1,
				RefContractYearTypeID: 1,
				CustomerBIN:           "123456789012",
				SupplierBIN:           "123456789013",
				CrDate:                "2023-01-01",
				FinYear:               2023,
				RefContractStatusID:   1,
				RefSubjectTypeID:      1,
				RefContractTypeID:     1,
				RegionID:              int32(region.Almaty),
			},
			wantError: true,
			reason:    apperror.ReasonContractSumNegative,
		},
		{
			name: "negative fakt sum",
			contract: contract.Contract{
				ID:                    1,
				ContractSum:           100000.0,
				FaktSum:               -95000.0,
				RootID:                1,
				ParentID:              1,
				RefContractYearTypeID: 1,
				CustomerBIN:           "123456789012",
				SupplierBIN:           "123456789013",
				CrDate:                "2023-01-01",
				FinYear:               2023,
				RefContractStatusID:   1,
				RefSubjectTypeID:      1,
				RefContractTypeID:     1,
				RegionID:              int32(region.Almaty),
			},
			wantError: true,
			reason:    apperror.ReasonActualSumNegative,
		},
		{
			name: "empty customer BIN",
			contract: contract.Contract{
				ID:                    1,
				ContractSum:           100000.0,
				FaktSum:               95000.0,
				RootID:                1,
				ParentID:              1,
				RefContractYearTypeID: 1,
				CustomerBIN:           "",
				SupplierBIN:           "123456789013",
				CrDate:                "2023-01-01",
				FinYear:               2023,
				RefContractStatusID:   1,
				RefSubjectTypeID:      1,
				RefContractTypeID:     1,
				RegionID:              int32(region.Almaty),
			},
			wantError: true,
			reason:    apperror.ReasonCustomerBINRequired,
		},
		{
			name: "invalid financial year",
			contract: contract.Contract{
				ID:                    1,
				ContractSum:           100000.0,
				FaktSum:               95000.0,
				RootID:                1,
				ParentID:              1,
				RefContractYearTypeID: 1,
				CustomerBIN:           "123456789012",
				SupplierBIN:           "123456789013",
				CrDate:                "2023-01-01",
				FinYear:               1999,
				RefContractStatusID:   1,
				RefSubjectTypeID:      1,
				RefContractTypeID:     1,
				RegionID:              int32(region.Almaty),
			},
			wantError: true,
			reason:    apperror.ReasonFinancialYearOutOfRange,
		},
		{
			name: "invalid region",
			contract: contract.Contract{
				ID:                    1,
				ContractSum:           100000.0,
				FaktSum:               95000.0,
				RootID:                1,
				ParentID:              1,
				RefContractYearTypeID: 1,
				CustomerBIN:           "123456789012",
				SupplierBIN:           "123456789013",
				CrDate:                "2023-01-01",
				FinYear:               2023,
				RefContractStatusID:   1,
				RefSubjectTypeID:      1,
				RefContractTypeID:     1,
				RegionID:              999,
			},
			wantError: true,
			reason:    apperror.ReasonInvalidRegion,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.contract.ValidateInvariants()

			if tt.wantError {
				require.Error(t, err)

				var appErr *apperror.Error
				require.ErrorAs(t, err, &appErr)
				assert.Equal(t, apperror.CategoryInvalidArgument, appErr.Category())
				assert.Equal(t, tt.reason, appErr.Reason())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
