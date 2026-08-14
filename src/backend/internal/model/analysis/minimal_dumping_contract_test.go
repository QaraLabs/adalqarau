package analysis_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMinimalDumpingContract_ToProto(t *testing.T) {
	t.Parallel()

	contract := analysis.MinimalDumpingContract{
		DumpingContractBase: analysis.DumpingContractBase{
			ID:                456,
			DumpingPercentage: 20.5,
			TotalPlannedSum:   200000.75,
			TotalContractSum:  180000.50,
			FaktTradeName:     "Minimal Trade Method",
			RegionID:          8,
			Year:              2025,
			Customer: company.Company{
				PID:        10,
				BIN:        "111111111111",
				NameRu:     "Minimal Customer",
				FullNameRu: "Minimal Customer Full",
			},
			Supplier: company.Company{
				PID:        20,
				BIN:        "222222222222",
				NameRu:     "Minimal Supplier",
				FullNameRu: "Minimal Supplier Full",
			},
		},
	}

	proto := contract.ToProto()

	assert.Equal(t, int64(456), proto.GetId())
	assert.InDelta(t, 20.5, proto.GetDumpingPercentage(), 0.001)
	assert.InDelta(t, 200000.75, proto.GetTotalPlannedSum(), 0.001)
	assert.InDelta(t, 180000.50, proto.GetTotalContractSum(), 0.001)
	assert.Equal(t, "Minimal Trade Method", proto.GetFaktTradeMethod())
	assert.Equal(t, int32(8), proto.GetRegionId())
	assert.Equal(t, int32(2025), proto.GetYear())

	// Test Customer proto
	assert.NotNil(t, proto.GetCustomer())
	assert.Equal(t, int64(10), proto.GetCustomer().GetPid())
	assert.Equal(t, "111111111111", proto.GetCustomer().GetBin())
	assert.Equal(t, "Minimal Customer", proto.GetCustomer().GetName())
	assert.Equal(t, "Minimal Customer Full", proto.GetCustomer().GetFullName())

	// Test Supplier proto
	assert.NotNil(t, proto.GetSupplier())
	assert.Equal(t, int64(20), proto.GetSupplier().GetPid())
	assert.Equal(t, "222222222222", proto.GetSupplier().GetBin())
	assert.Equal(t, "Minimal Supplier", proto.GetSupplier().GetName())
	assert.Equal(t, "Minimal Supplier Full", proto.GetSupplier().GetFullName())
}

func TestMinimalDumpingContract_ToProto_EmptyFields(t *testing.T) {
	t.Parallel()

	contract := analysis.MinimalDumpingContract{}

	proto := contract.ToProto()

	require.Empty(t, proto.GetId())
	require.Empty(t, proto.GetDumpingPercentage())
	require.Empty(t, proto.GetTotalPlannedSum())
	require.Empty(t, proto.GetTotalContractSum())
	require.Empty(t, proto.GetFaktTradeMethod())

	// Test empty Customer proto
	assert.NotNil(t, proto.GetCustomer())
	require.Empty(t, proto.GetCustomer().GetPid())
	require.Empty(t, proto.GetCustomer().GetBin())
	require.Empty(t, proto.GetCustomer().GetName())
	require.Empty(t, proto.GetCustomer().GetFullName())

	// Test empty Supplier proto
	assert.NotNil(t, proto.GetSupplier())
	require.Empty(t, proto.GetSupplier().GetPid())
	require.Empty(t, proto.GetSupplier().GetBin())
	require.Empty(t, proto.GetSupplier().GetName())
	require.Empty(t, proto.GetSupplier().GetFullName())
}
