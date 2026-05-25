package contract_test

import (
	"encoding/json"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContract_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		json    string
		want    contract.Contract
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
			want: contract.Contract{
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
			want: contract.Contract{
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
			want: contract.Contract{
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

			var c contract.Contract
			err := json.Unmarshal([]byte(tt.json), &c)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, c)
		})
	}
}

func TestContract_Fields(t *testing.T) {
	t.Parallel()

	c := contract.Contract{
		ID:          1,
		ContractSum: 1000.50,
		Supplier: company.Company{
			BIN:    "987654321098",
			NameRu: "Supplier Name",
		},
		Acts: []contract.Act{
			{TypeAct: 1},
		},
		ContractPayments: []contract.Payment{
			{ContractID: 1, PaySum: 500.0},
		},
	}

	expected := contract.Contract{
		ID:          1,
		ContractSum: 1000.50,
		Supplier: company.Company{
			BIN:    "987654321098",
			NameRu: "Supplier Name",
		},
		Acts: []contract.Act{
			{TypeAct: 1},
		},
		ContractPayments: []contract.Payment{
			{ContractID: 1, PaySum: 500.0},
		},
	}

	assert.Equal(t, expected, c)
}

func TestTrdBuy_Fields(t *testing.T) {
	t.Parallel()

	trdBuy := contract.TrdBuy{
		TotalSum: 1500.75,
	}

	expected := contract.TrdBuy{
		TotalSum: 1500.75,
	}

	assert.Equal(t, expected, trdBuy)
}

func TestFaktTradeMethods_Fields(t *testing.T) {
	t.Parallel()

	methods := contract.FaktTradeMethods{
		NameRu: "Method Name",
	}

	expected := contract.FaktTradeMethods{
		NameRu: "Method Name",
	}

	assert.Equal(t, expected, methods)
}

func TestAct_Fields(t *testing.T) {
	t.Parallel()

	act := contract.Act{
		TypeAct: 123,
	}

	expected := contract.Act{
		TypeAct: 123,
	}

	assert.Equal(t, expected, act)
}

func TestContractUnit_Fields(t *testing.T) {
	t.Parallel()

	plan := &contract.Plan{ID: 123}
	unit := contract.Unit{
		Plans: plan,
	}

	expected := contract.Unit{
		Plans: &contract.Plan{ID: 123},
	}

	assert.Equal(t, expected, unit)
}

func TestContract_ToContractsProto(t *testing.T) {
	t.Parallel()

	contracts := []contract.Contract{
		{
			ID:             1,
			ContractSum:    1000.50,
			FaktSum:        950.25,
			RootID:         10,
			ParentID:       20,
			CustomerBIN:    "123456789012",
			SupplierBIN:    "987654321098",
			CrDate:         "2023-01-01",
			LastUpdateDate: "2023-01-02",
			FinYear:        2023,
			FaktTradeName:  "Из одного источника",
		},
		{
			ID:             2,
			ContractSum:    2000.75,
			FaktSum:        1950.50,
			RootID:         30,
			ParentID:       40,
			CustomerBIN:    "456789123456",
			SupplierBIN:    "654321987654",
			CrDate:         "2023-02-01",
			LastUpdateDate: "2023-02-02",
			FinYear:        2023,
			FaktTradeName:  "Открытый конкурс",
		},
	}

	c := contract.Contract{}
	pbContracts := c.ToContractsProto(contracts)

	require.Len(t, pbContracts, 2)

	// Test first c
	assert.Equal(t, int64(1), pbContracts[0].GetId())
	assert.InDelta(t, 1000.50, pbContracts[0].GetContractSum(), 0.001)
	assert.InDelta(t, 950.25, pbContracts[0].GetFaktSum(), 0.001)
	assert.Equal(t, int64(10), pbContracts[0].GetRootId())
	assert.Equal(t, int64(20), pbContracts[0].GetParentId())
	assert.Equal(t, "123456789012", pbContracts[0].GetCustomerBin())
	assert.Equal(t, "987654321098", pbContracts[0].GetSupplierBin())
	assert.Equal(t, "2023-01-01", pbContracts[0].GetCrdate())
	assert.Equal(t, "2023-01-02", pbContracts[0].GetLastUpdateDate())
	assert.Equal(t, int32(2023), pbContracts[0].GetFinYear())
	assert.Equal(t, "Из одного источника", pbContracts[0].GetFaktTradeMethod())

	// Test second c
	assert.Equal(t, int64(2), pbContracts[1].GetId())
	assert.InDelta(t, 2000.75, pbContracts[1].GetContractSum(), 0.001)
	assert.InDelta(t, 1950.50, pbContracts[1].GetFaktSum(), 0.001)
	assert.Equal(t, int64(30), pbContracts[1].GetRootId())
	assert.Equal(t, int64(40), pbContracts[1].GetParentId())
	assert.Equal(t, "456789123456", pbContracts[1].GetCustomerBin())
	assert.Equal(t, "654321987654", pbContracts[1].GetSupplierBin())
	assert.Equal(t, "2023-02-01", pbContracts[1].GetCrdate())
	assert.Equal(t, "2023-02-02", pbContracts[1].GetLastUpdateDate())
	assert.Equal(t, int32(2023), pbContracts[1].GetFinYear())
	assert.Equal(t, "Открытый конкурс", pbContracts[1].GetFaktTradeMethod())
}

func TestContract_ToContractsProto_EmptySlice(t *testing.T) {
	t.Parallel()

	var contracts []contract.Contract
	c := contract.Contract{}
	pbContracts := c.ToContractsProto(contracts)

	require.Empty(t, pbContracts)
}

func TestContract_ToContractsProto_SingleContract(t *testing.T) {
	t.Parallel()

	contracts := []contract.Contract{
		{
			ID:          123,
			ContractSum: 500.0,
			FaktSum:     450.0,
		},
	}

	c := contract.Contract{}
	pbContracts := c.ToContractsProto(contracts)

	require.Len(t, pbContracts, 1)
	assert.Equal(t, int64(123), pbContracts[0].GetId())
	assert.InDelta(t, 500.0, pbContracts[0].GetContractSum(), 0.001)
	assert.InDelta(t, 450.0, pbContracts[0].GetFaktSum(), 0.001)
}
