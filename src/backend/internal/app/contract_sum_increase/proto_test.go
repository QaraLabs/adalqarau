package contractsumincrease

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContractDiffMappings(t *testing.T) {
	t.Parallel()

	diff := analysis.ContractDiff{
		ID: 1, LastID: 3, FirstID: 2, ContractSumDiffPercent: lo.ToPtr(12.34),
		Customer:      company.Company{PID: 10, BIN: "C"},
		Supplier:      company.Company{PID: 20, BIN: "S"},
		ContractCount: 4, RegionID: 5, FaktTradeName: "method", Year: 2026,
	}

	got := toProtoContractDiff(diff)
	assert.Equal(t, diff.ID, got.GetId())
	assert.Equal(t, diff.LastID, got.GetLastId())
	assert.Equal(t, diff.FirstID, got.GetFirstId())
	assert.InDelta(t, 12.34, got.GetContractSumDiffPercent(), 0.001)
	assert.Equal(t, diff.Customer.BIN, got.GetCustomer().GetBin())
	assert.Equal(t, diff.Supplier.BIN, got.GetSupplier().GetBin())
	assert.Equal(t, int32(diff.ContractCount), got.GetContractCount())
	assert.Equal(t, diff.RegionID, got.GetRegionId())
	assert.Equal(t, diff.FaktTradeName, got.GetFaktTradeMethod())
	assert.Equal(t, diff.Year, got.GetYear())

	require.Len(t, toProtoContractDiffs([]analysis.ContractDiff{diff}), 1)
	assert.Nil(t, toProtoContractDiffs(nil))
	assert.Zero(t, toProtoContractDiff(analysis.ContractDiff{}).GetContractSumDiffPercent())
}
