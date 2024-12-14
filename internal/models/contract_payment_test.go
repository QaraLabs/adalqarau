package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContractPayment_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expected      ContractPayment
		expectErr     bool
		expectedError string
	}{
		{
			name:      "Valid JSON with valid PaySum",
			input:     `{"payDate":"2024-12-01","paySum":"1000.50"}`,
			expected:  ContractPayment{PayDate: "2024-12-01", PaySum: 1000.50},
			expectErr: false,
		},
		{
			name:          "Invalid JSON format",
			input:         `{"payDate":"2024-12-01","paySum":1000.50`,
			expected:      ContractPayment{},
			expectErr:     true,
			expectedError: "unexpected end of JSON input",
		},
		{
			name:          "Invalid PaySum format",
			input:         `{"payDate":"2024-12-01","paySum":"invalid_number"}`,
			expected:      ContractPayment{},
			expectErr:     true,
			expectedError: "failed to parse PaySum: strconv.ParseFloat: parsing \"invalid_number\": invalid syntax",
		},
		{
			name:      "Missing PaySum field",
			input:     `{"payDate":"2024-12-01"}`,
			expected:  ContractPayment{PayDate: "2024-12-01", PaySum: 0.0},
			expectErr: false,
		},
		{
			name:      "Extra fields in JSON",
			input:     `{"payDate":"2024-12-01","paySum":"500.75","extraField":"extra"}`,
			expected:  ContractPayment{PayDate: "2024-12-01", PaySum: 500.75},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cp ContractPayment
			err := json.Unmarshal([]byte(tt.input), &cp)

			if tt.expectErr {
				assert.Error(t, err)
				if tt.expectedError != "" {
					assert.EqualError(t, err, tt.expectedError)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, cp)
			}
		})
	}
}
