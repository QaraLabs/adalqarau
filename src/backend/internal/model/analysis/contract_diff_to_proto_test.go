package analysis_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_sum_increase/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContractDiff_ToProto(t *testing.T) {
	t.Parallel()

	diff := analysis.ContractDiff{
		ID:                     10,
		LastID:                 20,
		FirstID:                5,
		ContractSumDiffPercent: lo.ToPtr(11.1),
		CustomerBIN:            "CB",
		SupplierBIN:            "SB",
		Customer:               company.Company{PID: 1, BIN: "CB"},
		Supplier:               company.Company{PID: 2, BIN: "SB"},
		RegionID:               7,
		Year:                   2024,
		ContractCount:          3,
		FaktTradeName:          "FTM",
	}

	p := diff.ToProto()
	assert.Equal(t, int64(10), p.GetId())
	assert.Equal(t, int64(20), p.GetLastId())
	assert.Equal(t, int64(5), p.GetFirstId())
	assert.InDelta(t, 11.1, p.GetContractSumDiffPercent(), 1e-9)
	assert.Equal(t, int32(7), p.GetRegionId())
	assert.Equal(t, int32(2024), p.GetYear())
	assert.Equal(t, int32(3), p.GetContractCount())
	assert.Equal(t, "FTM", p.GetFaktTradeMethod())

	require.NotNil(t, p.GetCustomer())
	require.NotNil(t, p.GetSupplier())
}

func TestContractDiff_ToProto_ZeroAndNil(t *testing.T) {
	t.Parallel()
	diff := analysis.ContractDiff{}
	p := diff.ToProto()
	// Nil floats mapped to zero via lo.FromPtr
	assert.InDelta(t, float64(0), p.GetContractSumDiffPercent(), 0.0001)
}

func TestContractDiff_ToProtoSlice_Multiple(t *testing.T) {
	t.Parallel()
	diffs := []analysis.ContractDiff{{ID: 1}, {ID: 2}}
	got := (&analysis.ContractDiff{}).ToProtoSlice(diffs)
	require.Len(t, got, 2)
	assert.Equal(t, int64(1), got[0].GetId())
	assert.Equal(t, int64(2), got[1].GetId())
}

func TestContractDiff_ToProto_Empty(t *testing.T) {
	t.Parallel()
	var diffs []analysis.ContractDiff
	got := (&analysis.ContractDiff{}).ToProtoSlice(diffs)
	var expected []*pb.ContractSumIncrease
	assert.Equal(t, expected, got)
}
