package analysis_test

import (
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDumpingContractBase_GetID(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{
		ID: 12345,
	}

	result := base.GetID()
	assert.Equal(t, int64(12345), result)
}

func TestDumpingContractBase_GetContractNumberSys(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{
		ContractNumberSys: "CONTRACT-123",
	}

	result := base.GetContractNumberSys()
	assert.Equal(t, "CONTRACT-123", result)
}

func TestDumpingContractBase_GetDumpingPercentage(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{
		DumpingPercentage: 15.75,
	}

	result := base.GetDumpingPercentage()
	assert.InDelta(t, 15.75, result, 0.001)
}

func TestDumpingContractBase_GetTotalPlannedSum(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{
		TotalPlannedSum: 100000.50,
	}

	result := base.GetTotalPlannedSum()
	assert.InDelta(t, 100000.50, result, 0.001)
}

func TestDumpingContractBase_GetTotalContractSum(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{
		TotalContractSum: 95000.25,
	}

	result := base.GetTotalContractSum()
	assert.InDelta(t, 95000.25, result, 0.001)
}

func TestDumpingContractBase_GetFaktTradeName(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{
		FaktTradeName: "Trade Method Name",
	}

	result := base.GetFaktTradeName()
	assert.Equal(t, "Trade Method Name", result)
}

func TestDumpingContractBase_GetCustomerBIN(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{
		CustomerBIN: "123456789012",
	}

	result := base.GetCustomerBIN()
	assert.Equal(t, "123456789012", result)
}

func TestDumpingContractBase_GetSupplierBIN(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{
		SupplierBIN: "987654321098",
	}

	result := base.GetSupplierBIN()
	assert.Equal(t, "987654321098", result)
}

func TestDumpingContractBase_GetRegionID(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{
		RegionID: 42,
	}

	result := base.GetRegionID()
	assert.Equal(t, 42, result)
}

func TestDumpingContractBase_GetYear(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{
		Year: 2023,
	}

	result := base.GetYear()
	assert.Equal(t, 2023, result)
}

func TestDumpingContractBase_GetStatus(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{
		Status: 1,
	}

	result := base.GetStatus()
	assert.Equal(t, 1, result)
}

func TestDumpingContractBase_GetReason(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{
		Reason: "Test reason",
	}

	result := base.GetReason()
	assert.Equal(t, "Test reason", result)
}

func TestDumpingContractBase_GetCreatedAt(t *testing.T) {
	t.Parallel()

	testTime := time.Date(2023, 5, 15, 14, 30, 45, 123456789, time.UTC)
	base := &analysis.DumpingContractBase{
		CreatedAt: testTime,
	}

	result := base.GetCreatedAt()
	expected := testTime.Format(time.RFC3339)
	assert.Equal(t, expected, result)
}

func TestDumpingContractBase_GetLastContractDate(t *testing.T) {
	t.Parallel()

	testDate := "2023-06-01"
	base := &analysis.DumpingContractBase{
		LastContractDate: &testDate,
	}

	result := base.GetLastContractDate()
	assert.NotNil(t, result)
	assert.Equal(t, testDate, *result)
}

func TestDumpingContractBase_GetLastContractDate_Nil(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{
		LastContractDate: nil,
	}

	result := base.GetLastContractDate()
	assert.Nil(t, result)
}

func TestDumpingContractBase_AllGetters_ZeroValues(t *testing.T) {
	t.Parallel()

	base := &analysis.DumpingContractBase{}

	require.Empty(t, base.GetID())
	require.Empty(t, base.GetContractNumberSys())
	require.Empty(t, base.GetDumpingPercentage())
	require.Empty(t, base.GetTotalPlannedSum())
	require.Empty(t, base.GetTotalContractSum())
	require.Empty(t, base.GetFaktTradeName())
	require.Empty(t, base.GetCustomerBIN())
	require.Empty(t, base.GetSupplierBIN())
	require.Empty(t, base.GetRegionID())
	require.Empty(t, base.GetYear())
	require.Empty(t, base.GetStatus())
	require.Empty(t, base.GetReason())
	require.Nil(t, base.GetLastContractDate())

	// GetCreatedAt with zero time
	expectedTime := time.Time{}.Format(time.RFC3339)
	require.Equal(t, expectedTime, base.GetCreatedAt())
}
