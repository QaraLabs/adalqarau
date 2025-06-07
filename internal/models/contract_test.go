package models_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
)

func TestContract_UnmarshalJSON(t *testing.T) {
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
			var contract models.Contract
			err := json.Unmarshal([]byte(tt.json), &contract)

			if (err != nil) != tt.wantErr {
				t.Errorf("Contract.UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				assertContractFields(t, contract, tt.want)
			}
		})
	}
}

func assertContractFields(t *testing.T, actual, expected models.Contract) {
	if actual.ID != expected.ID {
		t.Errorf("Contract.ID = %v, want %v", actual.ID, expected.ID)
	}
	if actual.ContractSum != expected.ContractSum {
		t.Errorf("Contract.ContractSum = %v, want %v", actual.ContractSum, expected.ContractSum)
	}
	if actual.FaktSum != expected.FaktSum {
		t.Errorf("Contract.FaktSum = %v, want %v", actual.FaktSum, expected.FaktSum)
	}
	if actual.RootID != expected.RootID {
		t.Errorf("Contract.RootID = %v, want %v", actual.RootID, expected.RootID)
	}
	if actual.CustomerBIN != expected.CustomerBIN {
		t.Errorf("Contract.CustomerBIN = %v, want %v", actual.CustomerBIN, expected.CustomerBIN)
	}
	if actual.SupplierBIN != expected.SupplierBIN {
		t.Errorf("Contract.SupplierBIN = %v, want %v", actual.SupplierBIN, expected.SupplierBIN)
	}
}

func TestContract_Fields(t *testing.T) {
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

	if contract.ID != 1 {
		t.Errorf("Contract.ID = %v, want %v", contract.ID, 1)
	}
	if contract.ContractSum != 1000.50 {
		t.Errorf("Contract.ContractSum = %v, want %v", contract.ContractSum, 1000.50)
	}
	if contract.Supplier.BIN != "987654321098" {
		t.Errorf("Contract.Supplier.BIN = %v, want %v", contract.Supplier.BIN, "987654321098")
	}
	if len(contract.Acts) != 1 {
		t.Errorf("Contract.Acts length = %v, want %v", len(contract.Acts), 1)
	}
	if len(contract.ContractPayments) != 1 {
		t.Errorf(
			"Contract.ContractPayments length = %v, want %v",
			len(contract.ContractPayments),
			1,
		)
	}
}

func TestTrdBuy_Fields(t *testing.T) {
	trdBuy := models.TrdBuy{
		TotalSum: 1500.75,
	}

	if trdBuy.TotalSum != 1500.75 {
		t.Errorf("TrdBuy.TotalSum = %v, want %v", trdBuy.TotalSum, 1500.75)
	}
}

func TestFaktTradeMethods_Fields(t *testing.T) {
	methods := models.FaktTradeMethods{
		NameRu: "Method Name",
	}

	if methods.NameRu != "Method Name" {
		t.Errorf("FaktTradeMethods.NameRu = %v, want %v", methods.NameRu, "Method Name")
	}
}

func TestAct_Fields(t *testing.T) {
	act := models.Act{
		TypeAct: 123,
	}

	if act.TypeAct != 123 {
		t.Errorf("Act.TypeAct = %v, want %v", act.TypeAct, 123)
	}
}

func TestContractUnit_Fields(t *testing.T) {
	plan := &models.Plan{ID: 123}
	unit := models.ContractUnit{
		Plans: plan,
	}

	if unit.Plans.ID != 123 {
		t.Errorf("ContractUnit.Plans.ID = %v, want %v", unit.Plans.ID, 123)
	}
}
