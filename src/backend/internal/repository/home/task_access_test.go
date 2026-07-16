package home

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

type taskQueriesStub struct {
	Queries
	myParams    []db.ListHomeMyTasksParams
	allParams   []db.ListHomeAllTasksParams
	countParams []db.CountHomeAllTasksParams
	myRows      []db.ListHomeMyTasksRow
	allRows     []db.ListHomeAllTasksRow
	total       int64
}

func (s *taskQueriesStub) ListHomeMyTasks(
	_ context.Context,
	params db.ListHomeMyTasksParams,
) ([]db.ListHomeMyTasksRow, error) {
	s.myParams = append(s.myParams, params)
	return s.myRows, nil
}

func (s *taskQueriesStub) ListHomeAllTasks(
	_ context.Context,
	params db.ListHomeAllTasksParams,
) ([]db.ListHomeAllTasksRow, error) {
	s.allParams = append(s.allParams, params)
	return s.allRows, nil
}

func (s *taskQueriesStub) CountHomeAllTasks(
	_ context.Context,
	params db.CountHomeAllTasksParams,
) (int64, error) {
	s.countParams = append(s.countParams, params)
	return s.total, nil
}

func TestTaskRepositoryPassesAuthorizationToListAndCountAndRejectsUnexpectedRows(t *testing.T) {
	t.Parallel()

	now := pgtype.Timestamptz{Time: time.Unix(1, 0), Valid: true}
	allowed := []string{indicatormodel.ContractSumIncrease, indicatormodel.SeasonalYearEndSpike}
	queries := &taskQueriesStub{
		myRows: []db.ListHomeMyTasksRow{
			{
				Indicator: indicatormodel.DuplicatePlanCosts, EntityID: 2,
				AssignedAt: now, RegionID: 1, TotalCount: 3,
			},
			{
				Indicator: indicatormodel.SeasonalYearEndSpike, EntityID: 1,
				AssignedAt: now, RegionID: 1, TotalCount: 3,
			},
			{
				Indicator: "FUTURE_UNCLASSIFIED_INDICATOR", EntityID: 3,
				AssignedAt: now, RegionID: 1, TotalCount: 3,
			},
		},
		allRows: []db.ListHomeAllTasksRow{
			{Indicator: indicatormodel.ContractSumIncrease, EntityID: 4, AssignedAt: now, RegionID: 1},
			{Indicator: indicatormodel.UnitQuantityAnomalies, EntityID: 5, AssignedAt: now, RegionID: 1},
		},
		total: 1,
	}
	repository := NewRepository(queries)

	myTasks, myTotal, err := repository.GetMyTasks(
		t.Context(), "admin", region.Regions{region.Unspecified}, allowed, 10,
	)
	require.NoError(t, err)
	require.Len(t, myTasks, 1)
	assert.Equal(t, indicatormodel.SeasonalYearEndSpike, myTasks[0].Indicator)
	assert.Equal(t, int64(1), myTotal)

	allTasks, allTotal, err := repository.GetAllTasks(
		t.Context(), region.Regions{region.Astana}, allowed, nil, 10,
	)
	require.NoError(t, err)
	require.Len(t, allTasks, 1)
	assert.Equal(t, indicatormodel.ContractSumIncrease, allTasks[0].Indicator)
	assert.Equal(t, int64(1), allTotal)

	require.Len(t, queries.myParams, 1)
	assert.Empty(t, queries.myParams[0].RegionIds)
	assert.Equal(t, allowed, queries.myParams[0].AllowedIndicatorIds)
	assert.Equal(t, int32(10), queries.myParams[0].LimitCount)
	require.Len(t, queries.allParams, 1)
	assert.Equal(t, []int32{1}, queries.allParams[0].RegionIds)
	assert.Equal(t, allowed, queries.allParams[0].AllowedIndicatorIds)
	require.Len(t, queries.countParams, 1)
	assert.Equal(t, queries.allParams[0].RegionIds, queries.countParams[0].RegionIds)
	assert.Equal(t, allowed, queries.countParams[0].AllowedIndicatorIds)
	assert.Equal(t, queries.allParams[0].IndicatorIds, queries.countParams[0].IndicatorIds)
}

func TestGetMyTasksReturnsFullAuthorizedTotalBeyondLimit(t *testing.T) {
	t.Parallel()

	now := pgtype.Timestamptz{Time: time.Unix(1, 0), Valid: true}
	publicIDs := indicatormodel.ViewerAccess{
		Regions: region.Regions{region.Astana}, RegionsKnown: true,
	}.TaskIndicatorIDs()
	protectedIDs := indicatormodel.ViewerAccess{
		IsAdmin: true,
		AccessibleFeatures: map[string]bool{
			indicatormodel.FeatureSeasonalYearEndSpike: true,
			indicatormodel.FeatureDuplicatePlanCosts:   true,
		},
		Regions: region.Regions{region.Astana}, RegionsKnown: true,
	}.TaskIndicatorIDs()
	tests := []struct {
		name        string
		regions     region.Regions
		allowed     []string
		rows        []db.ListHomeMyTasksRow
		wantRegions []int32
		wantTotal   int64
	}{
		{
			name:    "public assigned-region page",
			regions: region.Regions{region.Astana}, allowed: publicIDs,
			rows: []db.ListHomeMyTasksRow{
				{Indicator: publicIDs[0], EntityID: 1, AssignedAt: now, RegionID: 1, TotalCount: 14},
				{Indicator: publicIDs[1], EntityID: 2, AssignedAt: now, RegionID: 1, TotalCount: 14},
			},
			wantRegions: []int32{int32(region.Astana)}, wantTotal: 14,
		},
		{
			name:    "admin without flags all-region page",
			regions: region.Regions{region.Unspecified}, allowed: publicIDs,
			rows: []db.ListHomeMyTasksRow{
				{Indicator: publicIDs[0], EntityID: 3, AssignedAt: now, RegionID: 1, TotalCount: 17},
				{Indicator: publicIDs[1], EntityID: 4, AssignedAt: now, RegionID: 1, TotalCount: 17},
			},
			wantTotal: 17,
		},
		{
			name:    "feature-enabled admin assigned-region protected page",
			regions: region.Regions{region.Astana}, allowed: protectedIDs,
			rows: []db.ListHomeMyTasksRow{
				{
					Indicator: indicatormodel.SeasonalYearEndSpike, EntityID: 5,
					AssignedAt: now, RegionID: 1, TotalCount: 23,
				},
				{
					Indicator: indicatormodel.DuplicatePlanCosts, EntityID: 6,
					AssignedAt: now, RegionID: 1, TotalCount: 23,
				},
			},
			wantRegions: []int32{int32(region.Astana)}, wantTotal: 23,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &taskQueriesStub{myRows: tt.rows}
			repository := NewRepository(queries)

			tasks, total, err := repository.GetMyTasks(
				t.Context(), "analyst", tt.regions, tt.allowed, 2,
			)

			require.NoError(t, err)
			require.Len(t, tasks, 2)
			assert.Equal(t, tt.wantTotal, total)
			assert.Greater(t, total, int64(len(tasks)))
			require.Len(t, queries.myParams, 1)
			assert.Equal(t, tt.wantRegions, queries.myParams[0].RegionIds)
			assert.Equal(t, tt.allowed, queries.myParams[0].AllowedIndicatorIds)
			assert.Equal(t, int32(2), queries.myParams[0].LimitCount)
		})
	}
}

func TestTaskSQLCoversEveryExplicitTaskCatalogEntryWithAuthorizationAndHiddenFilters(t *testing.T) {
	t.Parallel()

	contents, err := os.ReadFile("../../../queries/home.sql")
	require.NoError(t, err)
	sql := string(contents)
	sections := []struct {
		start string
		end   string
	}{
		{"-- name: ListHomeMyTasks", "-- name: ListHomeActivity"},
		{"-- name: ListHomeAllTasks", "-- name: CountHomeAllTasks"},
		{"-- name: CountHomeAllTasks", "-- name: ListHomeAvailableYears"},
	}
	for _, section := range sections {
		start := strings.Index(sql, section.start)
		end := strings.Index(sql[start:], section.end)
		require.GreaterOrEqual(t, start, 0)
		require.Greater(t, end, 0)
		query := sql[start : start+end]
		for index := range indicatormodel.TaskCatalog() {
			position := index + 1
			assert.Contains(t, query, "["+strconv.Itoa(position)+"]")
		}
		assert.Equal(t, len(indicatormodel.TaskCatalog()), strings.Count(query, "ANY(sqlc.arg(allowed_indicator_ids)::text[])"))
		assert.Equal(t, len(indicatormodel.TaskCatalog()), strings.Count(query, "hidden = false"))
	}

	start := strings.Index(sql, "-- name: ListHomeMyTasks")
	end := strings.Index(sql[start:], "-- name: ListHomeActivity")
	require.GreaterOrEqual(t, start, 0)
	require.Greater(t, end, 0)
	myTasksQuery := sql[start : start+end]
	branchCount := len(indicatormodel.TaskCatalog())
	assert.Equal(t, branchCount, strings.Count(myTasksQuery, "status = sqlc.arg(status)"))
	assert.Equal(t, branchCount, strings.Count(myTasksQuery, "assigned_to = sqlc.arg(username)"))
	assert.Equal(t, branchCount, strings.Count(myTasksQuery, "cardinality(sqlc.arg(region_ids)::int[]) = 0"))
	assert.Equal(t, branchCount, strings.Count(myTasksQuery, "ANY(sqlc.arg(region_ids)::int[])"))
	assert.Equal(t, 1, strings.Count(myTasksQuery, "COUNT(*) OVER ()::bigint AS total_count"))
	assert.Less(
		t,
		strings.Index(myTasksQuery, "COUNT(*) OVER ()::bigint AS total_count"),
		strings.Index(myTasksQuery, "LIMIT sqlc.arg(limit_count)"),
	)
}
