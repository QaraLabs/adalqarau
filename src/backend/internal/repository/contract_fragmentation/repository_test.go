package contractfragmentation

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

func TestBuildContractFragmentationsParams(t *testing.T) {
	t.Parallel()

	filter := export.GetIndicatorFilter{
		Years:        []int32{2024, 2025},
		Months:       []int32{1, 12},
		TradeMethods: []string{"auction", "request"},
		Regions:      region.Regions{region.Astana, region.Almaty},
		TruCode:      "12.34",
		SearchText: export.SortOption{
			Customer:    "Customer name",
			CustomerBIN: "customer-bin",
			Supplier:    "Supplier name",
			ContractID:  "contract-id",
			TenderID:    "tender-id",
		},
		SortCriteria: []string{"cf.contract_count DESC", "cf.status ASC"},
		Offset:       20,
		Limit:        10,
	}

	params := buildContractFragmentationsParams(filter)

	assert.Equal(t, filter.Years, params.YearIds)
	assert.Equal(t, filter.Months, params.MonthIds)
	assert.Equal(t, []int32{1, 2}, params.RegionIds)
	assert.Equal(t, filter.TradeMethods, params.TradeMethodNames)
	require.NotNil(t, params.CustomerSearch)
	assert.Equal(t, "customer-bin", *params.CustomerSearch)
	require.NotNil(t, params.SupplierSearch)
	assert.Equal(t, "Supplier name", *params.SupplierSearch)
	require.NotNil(t, params.IDSearch)
	assert.Equal(t, "contract-id", *params.IDSearch)
	require.NotNil(t, params.TenderIDSearch)
	assert.Equal(t, "tender-id", *params.TenderIDSearch)
	require.NotNil(t, params.SortField)
	assert.Equal(t, "contract_count", *params.SortField)
	require.NotNil(t, params.SortAsc)
	assert.False(t, *params.SortAsc)
	assert.Equal(t, int32(20), params.OffsetCount)
	assert.Equal(t, int32(10), params.LimitCount)

}

func TestBuildContractFragmentationsParamsEmptyArraysMeanAll(t *testing.T) {
	t.Parallel()

	params := buildContractFragmentationsParams(export.GetIndicatorFilter{})

	assert.Empty(t, params.YearIds)
	assert.Empty(t, params.MonthIds)
	assert.Empty(t, params.RegionIds)
	assert.Empty(t, params.TradeMethodNames)
	assert.NotNil(t, params.YearIds)
	assert.NotNil(t, params.MonthIds)
	assert.NotNil(t, params.RegionIds)
	assert.NotNil(t, params.TradeMethodNames)
	assert.Nil(t, params.CustomerSearch)
	assert.Nil(t, params.SupplierSearch)
	assert.Nil(t, params.IDSearch)
	assert.Nil(t, params.TenderIDSearch)
	require.NotNil(t, params.SortField)
	assert.Equal(t, "total_sum", *params.SortField)
	require.NotNil(t, params.SortAsc)
	assert.False(t, *params.SortAsc)
}

func TestDefaultContractFragmentationListMatchesYearScoreIndex(t *testing.T) {
	params := buildContractFragmentationsParams(export.GetIndicatorFilter{Year: 2026, Limit: 20})
	require.True(t, isDefaultContractFragmentationList(params))

	query, err := os.ReadFile("../../../queries/contract_fragmentation.sql")
	require.NoError(t, err)
	source := string(query)
	start := strings.Index(source, "-- name: GetContractFragmentationsDefault :many")
	end := strings.Index(source[start:], "-- name: GetContractFragmentationsAll :many")
	require.NotEqual(t, -1, start)
	require.NotEqual(t, -1, end)
	sql := source[start : start+end]

	assert.Contains(t, sql, "cf.year = sqlc.arg('year_id')::int")
	assert.Contains(t, sql, "ORDER BY cf.total_sum DESC, cf.id")
}

func TestAvailableTradeMethodsUsesProcessorMethods(t *testing.T) {
	t.Parallel()

	repository := NewRepository(nil)

	methods, err := repository.AvailableTradeMethods(context.Background())

	require.NoError(t, err)
	assert.Equal(t, fragmentationFaktTradeNames(), methods)
}

func TestAvailableYearsUsesAnalyticsProjection(t *testing.T) {
	t.Parallel()

	query, err := os.ReadFile("../../../queries/contract_fragmentation.sql")
	require.NoError(t, err)

	filterOptionsQuery, _, _ := strings.Cut(string(query), "-- name: GetContractFragmentations")
	assert.Contains(t, filterOptionsQuery, "FROM analytics_indicators_by_year")
	assert.Contains(t, filterOptionsQuery, "WHERE indicator = sqlc.arg('indicator')")
	assert.Contains(t, filterOptionsQuery, "AND pending_count > 0")
	assert.NotContains(t, filterOptionsQuery, "indicators.contract_fragmentation")
}

func TestAvailableYearsUsesContractFragmentationIndicator(t *testing.T) {
	t.Parallel()

	queries := &contractFragmentationQueriesStub{years: []int32{2026, 2025}}
	repository := NewRepository(queries)

	years, err := repository.AvailableYears(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []int32{2026, 2025}, years)
	assert.Equal(t, contractFragmentationIndicator, queries.indicator)
}

func TestAvailableYearsPropagatesQueryError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("query unavailable")
	repository := NewRepository(&contractFragmentationQueriesStub{err: wantErr})

	_, err := repository.AvailableYears(context.Background())

	require.ErrorIs(t, err, wantErr)
}

type contractFragmentationQueriesStub struct {
	Queries

	indicator string
	years     []int32
	err       error
}

func (s *contractFragmentationQueriesStub) GetAvailableYearsContractFragmentation(
	_ context.Context,
	indicator string,
) ([]int32, error) {
	s.indicator = indicator
	return s.years, s.err
}

func TestExactIDDisablesUnfilteredDefaultList(t *testing.T) {
	params := buildContractFragmentationsParams(export.GetIndicatorFilter{Year: 2022, ExactID: new(int64(4479)), SearchText: export.SortOption{ID: "4479"}})
	require.Equal(t, new(int64(4479)), params.ExactID)
	require.False(t, isDefaultContractFragmentationList(params))
	require.Equal(t, new("4479"), params.IDSearch)
}
