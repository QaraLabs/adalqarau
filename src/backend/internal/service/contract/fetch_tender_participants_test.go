package contract

import (
	"context"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	contractModel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCollectUniqueTrdBuyIDs(t *testing.T) {
	t.Parallel()

	s := &Service{}

	tests := []struct {
		name      string
		contracts []contractModel.Contract
		expected  []int64
	}{
		{
			name:      "empty contracts",
			contracts: []contractModel.Contract{},
			expected:  []int64{},
		},
		{
			name: "contracts with no trd_buy_id",
			contracts: []contractModel.Contract{
				{ID: 1, TrdBuyID: 0},
				{ID: 2, TrdBuyID: 0},
			},
			expected: []int64{},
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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := s.collectUniqueTrdBuyIDs(tt.contracts)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCollectTenderObservationsKeepsFallbackAndNewestSourceTime(t *testing.T) {
	t.Parallel()

	observations := collectTenderObservations([]contractModel.Contract{
		{TrdBuyID: 10, LastUpdateDate: "bad"},
		{TrdBuyID: 20},
		{TrdBuyID: 10, LastUpdateDate: "2026-09-04T10:00:00Z"},
		{TrdBuyID: 10, LastUpdateDate: "2026-09-04T09:00:00Z"},
		{TrdBuyID: 30, LastUpdateDate: "2026-09-04T12:30:00"},
		{TrdBuyID: 0, LastUpdateDate: "2026-09-04T11:00:00Z"},
	})

	require.Len(t, observations, 3)
	assert.Equal(t, int64(10), observations[0].TrdBuyID)
	assert.Equal(t, time.Date(2026, 9, 4, 10, 0, 0, 0, time.UTC), observations[0].ObservedAt)
	assert.Equal(t, int64(20), observations[1].TrdBuyID)
	assert.True(t, observations[1].ObservedAt.IsZero())
	assert.Equal(t, int64(30), observations[2].TrdBuyID)
	assert.Equal(t, "2026-09-04T12:30:00+05:00", observations[2].ObservedAt.Format(time.RFC3339))
}

type tenderRepositoryStub struct {
	Repository
	trdBuyID     int64
	participants []contractModel.TenderParticipant
	calls        int
}

func (r *tenderRepositoryStub) SaveTenderParticipants(
	_ context.Context,
	trdBuyID int64,
	participants []contractModel.TenderParticipant,
) error {
	r.calls++
	r.trdBuyID = trdBuyID
	r.participants = participants
	return nil
}

func TestFetchTenderParticipantsReconcilesEmptyAndDeletedSnapshot(t *testing.T) {
	t.Parallel()

	repository := &tenderRepositoryStub{}
	client := procurementClientStub{fetchTenderParticipants: func(context.Context, int64, int) ([]contractModel.TenderParticipant, error) {
		return []contractModel.TenderParticipant{{ID: 1, IsDeleted: 1}}, nil
	}}
	service := NewIngestionService(repository, businessConfigRepositoryStub{}, client)

	require.NoError(t, service.FetchAndSaveTenderParticipantsByTrdBuyID(t.Context(), 42))
	assert.Equal(t, 1, repository.calls)
	assert.Equal(t, int64(42), repository.trdBuyID)
	assert.Empty(t, repository.participants)
}

func TestResolveTenderParticipantBIN(t *testing.T) {
	t.Parallel()

	s := &Service{}

	tests := []struct {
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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := s.resolveTenderParticipantBIN(tt.participant)
			assert.Equal(t, tt.expected, result)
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
