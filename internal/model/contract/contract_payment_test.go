package contract_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/contract"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContractPayment_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		json    string
		want    contract.ContractPayment
		wantErr bool
	}{
		{
			name: "Valid payment with string PaySum",
			json: `{
				"contractId": 123,
				"payDate": "2023-01-01",
				"paySum": "1500.75"
			}`,
			want: contract.ContractPayment{
				ContractID: 123,
				PayDate:    "2023-01-01",
				PaySum:     1500.75,
			},
			wantErr: false,
		},
		{
			name: "Valid payment with empty PaySum",
			json: `{
				"contractId": 456,
				"payDate": "2023-01-02",
				"paySum": ""
			}`,
			want: contract.ContractPayment{
				ContractID: 456,
				PayDate:    "2023-01-02",
				PaySum:     0,
			},
			wantErr: false,
		},
		{
			name: "Invalid PaySum format",
			json: `{
				"contractId": 789,
				"payDate": "2023-01-03",
				"paySum": "invalid"
			}`,
			want:    contract.ContractPayment{},
			wantErr: true,
		},
		{
			name: "Invalid JSON",
			json: `{
				"contractId": 123,
				"payDate": "2023-01-01",
			`,
			want:    contract.ContractPayment{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var payment contract.ContractPayment
			err := json.Unmarshal([]byte(tt.json), &payment)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want.ContractID, payment.ContractID)
			assert.Equal(t, tt.want.PayDate, payment.PayDate)
			assert.InDelta(t, tt.want.PaySum, payment.PaySum, 0)
		})
	}
}

func TestContractPayment_Fields(t *testing.T) {
	t.Parallel()

	payment := contract.ContractPayment{
		ContractID: 123,
		PayDate:    "2023-01-01",
		PaySum:     1500.75,
	}

	assert.Equal(t, int64(123), payment.ContractID)
	assert.Equal(t, "2023-01-01", payment.PayDate)
	assert.InDelta(t, 1500.75, payment.PaySum, 0)
}

func TestContractPayment_JSONMarshaling(t *testing.T) {
	t.Parallel()

	payment := contract.ContractPayment{
		ContractID: 456,
		PayDate:    "2023-12-31",
		PaySum:     2500.50,
	}

	data, err := json.Marshal(payment)
	require.NoError(t, err)

	var raw map[string]interface{}
	err = json.Unmarshal(data, &raw)
	require.NoError(t, err)

	assert.Equal(t, "2023-12-31", raw["payDate"])
	assert.InDelta(t, 2500.50, raw["paySum"].(float64), 0)

	jsonData := `{"contractId": 456, "payDate": "2023-12-31", "paySum": "2500.50"}`
	var unmarshaled contract.ContractPayment
	err = json.Unmarshal([]byte(jsonData), &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, payment, unmarshaled)
}

func TestContractPayment_ZeroValues(t *testing.T) {
	t.Parallel()

	var payment contract.ContractPayment

	assert.Equal(t, int64(0), payment.ContractID)
	assert.Empty(t, payment.PayDate)
	assert.InDelta(t, 0.0, payment.PaySum, 0)

	data, err := json.Marshal(payment)
	require.NoError(t, err)

	var raw map[string]interface{}
	err = json.Unmarshal(data, &raw)
	require.NoError(t, err)

	assert.Empty(t, raw["payDate"])
	assert.InDelta(t, 0.0, raw["paySum"], 0)

	jsonData := `{"contractId": 0, "payDate": "", "paySum": "0"}`
	var unmarshaled contract.ContractPayment
	err = json.Unmarshal([]byte(jsonData), &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, payment, unmarshaled)
}
