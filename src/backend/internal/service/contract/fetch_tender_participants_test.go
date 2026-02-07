package contract //nolint:testpackage // whitebox testing for internal functions

import (
	"testing"

	"github.com/DACA-Project/daca/src/backend/internal/model/company"
	contractModel "github.com/DACA-Project/daca/src/backend/internal/model/contract"
	"github.com/stretchr/testify/assert"
)

func TestCollectUniqueTrdBuyIDs(t *testing.T) {
	t.Parallel()

	s := &Service{}

	testCases := []struct {
		name      string
		contracts []contractModel.Contract
		expected  []int64
	}{
		{
			name:      "empty contracts",
			contracts: []contractModel.Contract{},
			expected:  nil,
		},
		{
			name: "contracts with no trd_buy_id",
			contracts: []contractModel.Contract{
				{ID: 1, TrdBuyID: 0},
				{ID: 2, TrdBuyID: 0},
			},
			expected: nil,
		},
		{
			name: "contracts with unique trd_buy_ids",
			contracts: []contractModel.Contract{
				{ID: 1, TrdBuyID: 100},
				{ID: 2, TrdBuyID: 200},
				{ID: 3, TrdBuyID: 300},
			},
			expected: []int64{100, 200, 300},
		},
		{
			name: "contracts with duplicate trd_buy_ids",
			contracts: []contractModel.Contract{
				{ID: 1, TrdBuyID: 100},
				{ID: 2, TrdBuyID: 100},
				{ID: 3, TrdBuyID: 200},
				{ID: 4, TrdBuyID: 100},
			},
			expected: []int64{100, 200},
		},
		{
			name: "contracts with mixed zero and non-zero trd_buy_ids",
			contracts: []contractModel.Contract{
				{ID: 1, TrdBuyID: 0},
				{ID: 2, TrdBuyID: 100},
				{ID: 3, TrdBuyID: 0},
				{ID: 4, TrdBuyID: 200},
			},
			expected: []int64{100, 200},
		},
		{
			name: "contracts with negative trd_buy_id",
			contracts: []contractModel.Contract{
				{ID: 1, TrdBuyID: -1},
				{ID: 2, TrdBuyID: 100},
			},
			expected: []int64{100},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := s.collectUniqueTrdBuyIDs(tc.contracts)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestResolveTenderParticipantBIN(t *testing.T) {
	t.Parallel()

	s := &Service{}

	testCases := []struct {
		name        string
		participant contractModel.TenderParticipant
		expected    string
	}{
		{
			name: "supplier_bin set directly",
			participant: contractModel.TenderParticipant{
				SupplierBIN: "123456789012",
			},
			expected: "123456789012",
		},
		{
			name: "supplier_bin with whitespace",
			participant: contractModel.TenderParticipant{
				SupplierBIN: "  123456789012  ",
			},
			expected: "123456789012",
		},
		{
			name: "bin from supplier object",
			participant: contractModel.TenderParticipant{
				SupplierBIN: "",
				Supplier: company.Company{
					BIN: "987654321098",
				},
			},
			expected: "987654321098",
		},
		{
			name: "iin from supplier object",
			participant: contractModel.TenderParticipant{
				SupplierBIN: "",
				Supplier: company.Company{
					BIN: "",
					IIN: "111222333444",
				},
			},
			expected: "111222333444",
		},
		{
			name: "supplier_bin takes precedence over supplier.bin",
			participant: contractModel.TenderParticipant{
				SupplierBIN: "direct_bin",
				Supplier: company.Company{
					BIN: "object_bin",
					IIN: "object_iin",
				},
			},
			expected: "direct_bin",
		},
		{
			name: "supplier.bin takes precedence over supplier.iin",
			participant: contractModel.TenderParticipant{
				SupplierBIN: "",
				Supplier: company.Company{
					BIN: "object_bin",
					IIN: "object_iin",
				},
			},
			expected: "object_bin",
		},
		{
			name: "all empty returns empty",
			participant: contractModel.TenderParticipant{
				SupplierBIN: "",
				Supplier: company.Company{
					BIN: "",
					IIN: "",
				},
			},
			expected: "",
		},
		{
			name: "whitespace only is treated as empty",
			participant: contractModel.TenderParticipant{
				SupplierBIN: "   ",
				Supplier: company.Company{
					BIN: "   ",
					IIN: "actual_iin",
				},
			},
			expected: "actual_iin",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := s.resolveTenderParticipantBIN(tc.participant)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestEnrichTenderParticipants(t *testing.T) {
	t.Parallel()

	s := &Service{}

	t.Run("enriches bin and names", func(t *testing.T) {
		t.Parallel()

		participants := []contractModel.TenderParticipant{
			{
				SupplierBIN: "",
				Supplier: company.Company{
					BIN:        "123456789012",
					NameRu:     "Company Name",
					FullNameRu: "Full Company Name",
				},
			},
		}

		result := s.enrichTenderParticipants(participants)

		assert.Len(t, result, 1)
		assert.Equal(t, "123456789012", result[0].SupplierBIN)
		assert.Equal(t, "Company Name", result[0].SupplierName)
		assert.Equal(t, "Full Company Name", result[0].SupplierFullName)
	})

	t.Run("does not override existing names", func(t *testing.T) {
		t.Parallel()

		participants := []contractModel.TenderParticipant{
			{
				SupplierBIN:      "direct_bin",
				SupplierName:     "Direct Name",
				SupplierFullName: "Direct Full Name",
				Supplier: company.Company{
					BIN:        "object_bin",
					NameRu:     "Object Name",
					FullNameRu: "Object Full Name",
				},
			},
		}

		result := s.enrichTenderParticipants(participants)

		assert.Len(t, result, 1)
		assert.Equal(t, "direct_bin", result[0].SupplierBIN)
		assert.Equal(t, "Direct Name", result[0].SupplierName)
		assert.Equal(t, "Direct Full Name", result[0].SupplierFullName)
	})

	t.Run("empty participants", func(t *testing.T) {
		t.Parallel()

		participants := []contractModel.TenderParticipant{}

		result := s.enrichTenderParticipants(participants)

		assert.Empty(t, result)
	})

	t.Run("multiple participants", func(t *testing.T) {
		t.Parallel()

		participants := []contractModel.TenderParticipant{
			{
				SupplierBIN: "bin1",
				Supplier: company.Company{
					NameRu: "Name 1",
				},
			},
			{
				Supplier: company.Company{
					BIN:    "bin2",
					NameRu: "Name 2",
				},
			},
		}

		result := s.enrichTenderParticipants(participants)

		assert.Len(t, result, 2)
		assert.Equal(t, "bin1", result[0].SupplierBIN)
		assert.Equal(t, "Name 1", result[0].SupplierName)
		assert.Equal(t, "bin2", result[1].SupplierBIN)
		assert.Equal(t, "Name 2", result[1].SupplierName)
	})
}

func TestNewContractService(t *testing.T) {
	t.Parallel()

	t.Run("creates service with nil dependencies", func(t *testing.T) {
		t.Parallel()

		service := NewContractService(nil, nil)

		assert.NotNil(t, service)
	})
}
