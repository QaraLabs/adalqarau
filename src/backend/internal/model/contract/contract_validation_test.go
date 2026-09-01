package contract_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContract_ValidateInvariants(t *testing.T) {
	tests := []struct {
		name      string
		contract  contract.Contract
		wantError bool
		errorMsg  string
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
			errorMsg:  "не может быть отрицательной",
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
			errorMsg:  "не может быть отрицательной",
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
			errorMsg:  "не может быть пустым",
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
			errorMsg:  fmt.Sprintf("должен быть между 2016 и %d", time.Now().Year()),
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
			errorMsg:  "недопустимое значение региона",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.contract.ValidateInvariants()

			if tt.wantError {
				require.Error(t, err)

				ok, mapped := human_error.FromApplicationError(err)
				require.True(t, ok)

				// The presentation boundary preserves the established human message.
				var humanErr *human_error.HumanError
				require.ErrorAs(t, mapped, &humanErr)
				assert.NotNil(t, humanErr.GRPCStatus())
				assert.NotEmpty(t, humanErr.Description())

				assert.Contains(t, humanErr.Description(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
