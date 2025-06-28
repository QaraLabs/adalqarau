package models_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContract_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		json    string
		want    models.Contract
		wantErr bool
	}{
		{
			name: "Valid contract with string numbers",
			json: `{
				"id": 123,
				"contractSum": "1000.50",
				"faktSum": "900.25",
				"rootId": 456,
				"parentId": 789,
				"refContractYearTypeId": 1,
				"customerBin": "123456789012",
				"supplierBiin": "987654321098",
				"crdate": "2023-01-01",
				"lastUpdateDate": "2023-01-02",
				"finYear": 2023,
				"refContractStatusId": 1,
				"refSubjectTypeId": 2,
				"refContractTypeId": 3,
				"customerLegalAddress": "Customer Address",
				"supplierLegalAddress": "Supplier Address",
				"contractNumberSys": "CONTRACT-001",
				"regionId": 1,
				"faktTradeName": "Trade Method"
			}`,
			want: models.Contract{
				ID:                    123,
				ContractSum:           1000.50,
				FaktSum:               900.25,
				RootID:                456,
				ParentID:              789,
				RefContractYearTypeID: 1,
				CustomerBIN:           "123456789012",
				SupplierBIN:           "987654321098",
				CrDate:                "2023-01-01",
				LastUpdateDate:        "2023-01-02",
				FinYear:               2023,
				RefContractStatusID:   1,
				RefSubjectTypeID:      2,
				RefContractTypeID:     3,
				CustomerLegalAddress:  "Customer Address",
				SupplierLegalAddress:  "Supplier Address",
				ContractNumberSys:     "CONTRACT-001",
				RegionID:              1,
				FaktTradeName:         "Trade Method",
			},
			wantErr: false,
		},
		{
			name: "Valid contract with numeric numbers",
			json: `{
				"id": 123,
				"contractSum": 1000.50,
				"faktSum": 900.25,
				"rootId": 456
			}`,
			want: models.Contract{
				ID:          123,
				ContractSum: 1000.50,
				FaktSum:     900.25,
				RootID:      456,
			},
			wantErr: false,
		},
		{
			name: "Valid contract with int numbers",
			json: `{
				"id": 123,
				"contractSum": 1000,
				"faktSum": 900,
				"rootId": 456
			}`,
			want: models.Contract{
				ID:          123,
				ContractSum: 1000.0,
				FaktSum:     900.0,
				RootID:      456,
			},
			wantErr: false,
		},
		{
			name: "Invalid JSON",
			json: `{
				"id": 123,
				"contractSum": "invalid",
			`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var contract models.Contract
			err := json.Unmarshal([]byte(tt.json), &contract)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, contract)
		})
	}
}

func TestContract_Fields(t *testing.T) {
	t.Parallel()

	contract := models.Contract{
		ID:          1,
		ContractSum: 1000.50,
		Supplier: models.Company{
			BIN:    "987654321098",
			NameRu: "Supplier Name",
		},
		Acts: []models.Act{
			{TypeAct: 1},
		},
		ContractPayments: []models.ContractPayment{
			{ContractID: 1, PaySum: 500.0},
		},
	}

	expected := models.Contract{
		ID:          1,
		ContractSum: 1000.50,
		Supplier: models.Company{
			BIN:    "987654321098",
			NameRu: "Supplier Name",
		},
		Acts: []models.Act{
			{TypeAct: 1},
		},
		ContractPayments: []models.ContractPayment{
			{ContractID: 1, PaySum: 500.0},
		},
	}

	assert.Equal(t, expected, contract)
}

func TestTrdBuy_Fields(t *testing.T) {
	t.Parallel()

	trdBuy := models.TrdBuy{
		TotalSum: 1500.75,
	}

	expected := models.TrdBuy{
		TotalSum: 1500.75,
	}

	assert.Equal(t, expected, trdBuy)
}

func TestFaktTradeMethods_Fields(t *testing.T) {
	t.Parallel()

	methods := models.FaktTradeMethods{
		NameRu: "Method Name",
	}

	expected := models.FaktTradeMethods{
		NameRu: "Method Name",
	}

	assert.Equal(t, expected, methods)
}

func TestAct_Fields(t *testing.T) {
	t.Parallel()

	act := models.Act{
		TypeAct: 123,
	}

	expected := models.Act{
		TypeAct: 123,
	}

	assert.Equal(t, expected, act)
}

func TestContractUnit_Fields(t *testing.T) {
	t.Parallel()

	plan := &models.Plan{ID: 123}
	unit := models.ContractUnit{
		Plans: plan,
	}

	expected := models.ContractUnit{
		Plans: &models.Plan{ID: 123},
	}

	assert.Equal(t, expected, unit)
}
