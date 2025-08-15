package analysis_test

import (
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/company"
	pb "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// no local pointer helpers; prefer lo.ToPtr

func TestContractDiff_ToProtoSlice_Empty(t *testing.T) {
	t.Parallel()
	var diffs []analysis.ContractDiff

	got := (&analysis.ContractDiff{}).ToProtoSlice(diffs)

	// Should return a zero-length slice
	assert.Empty(t, got)
	// And be equal to a nil slice (implementation currently returns nil)
	var expected []*pb.ContractDiff
	assert.Equal(t, expected, got)
}

func TestContractDiff_ToProtoSlice_Single(t *testing.T) {
	t.Parallel()
	csp := analysis.ContractDiff{
		ID:                     1,
		LastID:                 3,
		FirstID:                2,
		ContractSumDiffPercent: lo.ToPtr(12.34),
		FaktSumDiffPercent:     lo.ToPtr(56.78),
		CustomerBIN:            "CUSTBIN",
		SupplierBIN:            "SUPPBIN",
		Customer: company.Company{
			PID:        10,
			BIN:        "CUSTBIN",
			NameRu:     "Customer 1",
			FullNameRu: "Customer 1 Full",
		},
		Supplier: company.Company{
			PID:        20,
			BIN:        "SUPPBIN",
			NameRu:     "Supplier 1",
			FullNameRu: "Supplier 1 Full",
		},
		RegionID:      5,
		FaktTradeName: "two-stage",
	}

	got := (&analysis.ContractDiff{}).ToProtoSlice([]analysis.ContractDiff{csp})

	require.Len(t, got, 1)
	g := got[0]

	assert.Equal(t, int64(1), g.GetId())
	assert.Equal(t, int64(3), g.GetLastId())
	assert.Equal(t, int64(2), g.GetFirstId())
	assert.InEpsilon(t, 12.34, g.GetContractSumDiffPercent(), 1e-9)
	assert.InEpsilon(t, 56.78, g.GetFaktSumDiffPercent(), 1e-9)
	assert.Equal(t, "CUSTBIN", g.GetCustomerBin())
	assert.Equal(t, "SUPPBIN", g.GetSupplierBin())
	assert.Equal(t, int32(5), g.GetRegionId())
	assert.Equal(t, "two-stage", g.GetFaktTradeMethod())

	require.NotNil(t, g.GetCustomer())
	assert.Equal(t, int64(10), g.GetCustomer().GetPid())
	assert.Equal(t, "CUSTBIN", g.GetCustomer().GetBin())
	assert.Equal(t, "Customer 1", g.GetCustomer().GetName())
	assert.Equal(t, "Customer 1 Full", g.GetCustomer().GetFullName())

	require.NotNil(t, g.GetSupplier())
	assert.Equal(t, int64(20), g.GetSupplier().GetPid())
	assert.Equal(t, "SUPPBIN", g.GetSupplier().GetBin())
	assert.Equal(t, "Supplier 1", g.GetSupplier().GetName())
	assert.Equal(t, "Supplier 1 Full", g.GetSupplier().GetFullName())
}

func TestContractDiff_ToProtoSlice_NilPointers(t *testing.T) {
	t.Parallel()
	csp := analysis.ContractDiff{
		ID:          42,
		LastID:      43,
		FirstID:     41,
		CustomerBIN: "CB",
		SupplierBIN: "SB",
		Customer:    company.Company{BIN: "CB"},
		Supplier:    company.Company{BIN: "SB"},
		RegionID:    1,
		// ContractSumDiffPercent and FaktSumDiffPercent are nil
	}

	got := (&analysis.ContractDiff{}).ToProtoSlice([]analysis.ContractDiff{csp})

	require.Len(t, got, 1)
	g := got[0]

	// Nil float pointers map to zero values in proto
	assert.InDelta(t, float64(0), g.GetContractSumDiffPercent(), 0.0001)
	assert.InDelta(t, float64(0), g.GetFaktSumDiffPercent(), 0.0001)
}
