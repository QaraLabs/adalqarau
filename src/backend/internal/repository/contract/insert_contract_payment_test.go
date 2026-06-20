package contract

import (
	"testing"

	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/stretchr/testify/assert"
)

func TestCollectUniqueContractPayments(t *testing.T) {
	tests := []struct {
		name      string
		contracts []contractmodel.Contract
		want      []contractPaymentRow
	}{
		{
			name: "deduplicates repeated payment keys with last value",
			contracts: []contractmodel.Contract{
				{
					ID: 100,
					ContractPayments: []contractmodel.Payment{
						{PayDate: "2026-06-20 00:00:00", PaySum: 100},
						{PayDate: "2026-06-20T00:00:00", PaySum: 150},
						{PayDate: "2026-06-21", PaySum: 200},
					},
				},
				{
					ID: 200,
					ContractPayments: []contractmodel.Payment{
						{PayDate: "2026-06-20 00:00:00", PaySum: 300},
					},
				},
			},
			want: []contractPaymentRow{
				{contractID: 100, payDate: "2026-06-20T00:00:00", paySum: 150},
				{contractID: 100, payDate: "2026-06-21", paySum: 200},
				{contractID: 200, payDate: "2026-06-20 00:00:00", paySum: 300},
			},
		},
		{
			name: "skips empty dates and zero sums",
			contracts: []contractmodel.Contract{
				{
					ID: 100,
					ContractPayments: []contractmodel.Payment{
						{PayDate: "", PaySum: 100},
						{PayDate: "   ", PaySum: 100},
						{PayDate: "2026-06-20", PaySum: 0},
					},
				},
			},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := collectUniqueContractPayments(tt.contracts)
			assert.Equal(t, tt.want, got)
		})
	}
}
