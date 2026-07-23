package home

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

type activityQueriesStub struct {
	Queries
	params []db.ListHomeActivityParams
	rows   []db.ListHomeActivityRow
}

func (s *activityQueriesStub) ListHomeActivity(
	_ context.Context,
	params db.ListHomeActivityParams,
) ([]db.ListHomeActivityRow, error) {
	s.params = append(s.params, params)
	return s.rows, nil
}

func TestActivityRepositoryPassesIndicatorAndCanonicalRegionScopesToSQL(t *testing.T) {
	t.Parallel()

	queries := &activityQueriesStub{}
	repository := NewRepository(queries)
	indicatorIDs := []int32{1, 7, 11}
	username := "analyst"

	_, err := repository.GetMyActivity(
		context.Background(),
		username,
		region.Regions{region.Astana},
		indicatorIDs,
		20,
	)
	require.NoError(t, err)
	_, err = repository.GetRecentDecisions(
		context.Background(),
		region.Regions{region.Unspecified},
		indicatorIDs,
		10,
	)
	require.NoError(t, err)
	_, err = repository.GetTeamActivity(
		context.Background(),
		nil,
		nil,
		indicatorIDs,
		50,
	)
	require.NoError(t, err)

	require.Len(t, queries.params, 3)
	assert.Equal(t, []int32{int32(region.Astana)}, queries.params[0].RegionIds)
	assert.Equal(t, indicatorIDs, queries.params[0].IndicatorIds)
	require.NotNil(t, queries.params[0].Username)
	assert.Equal(t, username, *queries.params[0].Username)
	assert.Empty(t, queries.params[0].Statuses)

	assert.Empty(t, queries.params[1].RegionIds)
	assert.Equal(t, []int32{StatusResolved, StatusRejected}, queries.params[1].Statuses)
	assert.Nil(t, queries.params[1].Username)

	assert.Empty(t, queries.params[2].RegionIds)
	assert.Empty(t, queries.params[2].Statuses)
	assert.Nil(t, queries.params[2].Username)
}

func TestActivityRepositoryMapsLegacyEventMetadataAndRejectsUnknownRows(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.July, 15, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		eventID   int32
		indicator string
		label     string
	}{
		{7, "JOINT_BIDDERS", "Совместные участия в тендерах"},
		{8, "ANOMALOUS_PRICES", "Аномальные цены"},
		{9, "CONTRACT_FRAGMENTATION", "Фрагментация договора"},
		{11, "SEASONAL_YEAR_END_SPIKE", "Сезонный всплеск в конце года"},
		{12, "DUPLICATE_PLAN_COSTS", "Дублирование затрат в планах"},
		{13, "UNIT_QUANTITY_ANOMALIES", "Аномалии цены за единицу ТРУ"},
	}
	rows := make([]db.ListHomeActivityRow, 0, len(tests)+1)
	for index, tt := range tests {
		rows = append(rows, db.ListHomeActivityRow{
			ID: int64(index + 1), CreatedAt: pgtype.Timestamptz{Time: now, Valid: true},
			Status: StatusResolved, Indicator: tt.eventID, IndicatorID: int64(100 + index),
			Login: "admin", RegionID: int32(region.Astana),
		})
	}
	rows = append(rows, db.ListHomeActivityRow{
		ID: 999, CreatedAt: pgtype.Timestamptz{Time: now, Valid: true},
		Status: StatusResolved, Indicator: 999, IndicatorID: 999,
		Login: "admin", RegionID: int32(region.Astana),
	})
	queries := &activityQueriesStub{rows: rows}
	repository := NewRepository(queries)

	items, err := repository.GetTeamActivity(
		context.Background(), nil, nil, []int32{7, 8, 9, 11, 12, 13}, 50,
	)
	require.NoError(t, err)
	require.Len(t, items, len(tests))

	for index, tt := range tests {
		assert.Equal(t, tt.indicator, items[index].Indicator)
		assert.Equal(t, tt.label, items[index].IndicatorLabel)
		assert.Equal(t, int64(100+index), items[index].EntityID)
		assert.Equal(t, "admin", items[index].Username)
		assert.Equal(t, int32(region.Astana), items[index].RegionID)
	}
}

func TestActivitySQLRequiresOneVisibleRawBackingCandidate(t *testing.T) {
	t.Parallel()

	contents, err := os.ReadFile("../../../queries/home.sql")
	require.NoError(t, err)
	sql := string(contents)
	start := strings.Index(sql, "-- name: ListHomeActivity")
	end := strings.Index(sql[start:], "-- name: ListHomeAllTasks")
	require.GreaterOrEqual(t, start, 0)
	require.Greater(t, end, 0)
	activitySQL := sql[start : start+end]
	candidatesStart := strings.Index(activitySQL, "event_region_candidates AS")
	candidatesEnd := strings.Index(activitySQL, "event_regions AS")
	require.GreaterOrEqual(t, candidatesStart, 0)
	require.Greater(t, candidatesEnd, candidatesStart)
	candidateSQL := activitySQL[candidatesStart:candidatesEnd]

	for _, table := range []string{
		"indicators.contract_sum_increase",
		"partnerships.partnership_intensity_years",
		"indicators.accelerated_payments",
		"indicators.super_dumping",
		"indicators.minimal_dumping",
		"partnerships.joint_bidders_2_identity",
		"partnerships.joint_bidders_3_identity",
		"indicators.anomalous_prices",
		"indicators.contract_fragmentation",
		"indicators.seasonal_year_end_spike",
		"indicators.duplicate_plan_costs",
		"indicators.unit_quantity_anomalies",
	} {
		assert.Equal(t, 1, strings.Count(candidateSQL, table), table)
	}
	assert.NotContains(t, candidateSQL, "hidden = false")
	assert.Equal(t, 12, strings.Count(candidateSQL, ".hidden"))
	assert.Contains(t, activitySQL, "COUNT(*)::integer AS candidate_count")
	assert.Contains(t, activitySQL, "WHERE er.candidate_count = 1")
	assert.Contains(t, activitySQL, "AND er.hidden = false")
	assert.Contains(t, activitySQL, "OR er.region_id = ANY(sqlc.arg(region_ids)::int[])")
	assert.NotContains(t, activitySQL, "MIN(region_id)")
	assert.NotContains(t, activitySQL, "ARRAY_AGG(DISTINCT region_id)")
}
