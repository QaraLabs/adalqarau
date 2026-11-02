package unloadexcel

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	shared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestToProtoPreservesV1Shape(t *testing.T) {
	t.Parallel()

	filter := export.GetIndicatorFilter{
		Page: 2, Limit: 25, Years: []int32{2024}, TradeMethods: []string{"auction"},
		Regions:    region.Regions{region.Astana},
		SearchText: export.SortOption{Customer: "customer", SupplierBIN: "supplier-bin"},
		Sort: &export.SortCriteria{
			SortField: "ACTUAL_PRICE", SortOrder: export.SortOrderDescending,
			Indicator: export.SortIndicatorAnomalousPrices,
		},
	}

	got := requestToProto(filter)
	assert.Equal(t, int32(2), got.GetPagination().GetPage())
	assert.Equal(t, int32(25), got.GetPagination().GetLimit())
	assert.Equal(t, []int32{2024}, got.GetCommonFilters().GetYears())
	assert.Equal(t, []string{"auction"}, got.GetCommonFilters().GetTradeMethods())
	assert.Equal(t, []shared.Region{shared.Region_REGION_ASTANA}, got.GetCommonFilters().GetRegions())
	assert.Equal(t, "customer", got.GetCommonFilters().GetSearch().GetCustomer())
	assert.Equal(t, "supplier-bin", got.GetCommonFilters().GetSearch().GetSupplierBin())
	assert.Equal(t, shared.SortOrder_SORT_ORDER_DESC, got.GetSort().GetSortOrder())
	assert.Equal(t, shared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES, got.GetSort().GetIndicator())
}

func TestRequestToProtoReadsSingularKeysOfOldUnloadRows(t *testing.T) {
	t.Parallel()

	var filter export.GetIndicatorFilter
	require.NoError(t, json.Unmarshal([]byte(`{"page":1,"limit":20,"year":2023,"faktTradeMethod":"auction"}`), &filter))

	got := requestToProto(filter)
	assert.Equal(t, []int32{2023}, got.GetCommonFilters().GetYears())
	assert.Equal(t, []string{"auction"}, got.GetCommonFilters().GetTradeMethods())
}

func TestSuspiciousDateFiltersRoundTripThroughPersistedUnload(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		from         string
		through      string
		utcOffsetSec int
	}{
		{name: "2016 Almaty offset", from: "2016-12-20", through: "2016-12-20", utcOffsetSec: 6 * 60 * 60},
		{name: "2018 persisted export date", through: "2018-03-27", utcOffsetSec: 6 * 60 * 60},
		{name: "2026 Almaty offset", from: "2026-09-01", through: "2026-09-30", utcOffsetSec: 5 * 60 * 60},
		{name: "open upper bound", from: "2018-03-27", utcOffsetSec: 6 * 60 * 60},
		{name: "open lower bound", through: "2018-03-27", utcOffsetSec: 6 * 60 * 60},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			from, through, err := handlers.ParseInclusiveCalendarDateRange(tt.from, tt.through)
			require.NoError(t, err)
			for _, value := range []*time.Time{from, through} {
				if value != nil {
					_, offset := value.Zone()
					assert.Equal(t, tt.utcOffsetSec, offset)
				}
			}

			filter := export.GetIndicatorFilter{
				SuspiciousFromDate:  from,
				SuspiciousToDate:    through,
				SuspiciousStatusIDs: []int64{455},
			}
			persisted, err := json.Marshal(filter)
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(persisted, &filter))

			got := requestToProto(filter)
			assert.Equal(t, tt.from, got.GetSuspiciousUpdatedFrom())
			assert.Equal(t, tt.through, got.GetSuspiciousUpdatedThrough())
			assert.Equal(t, []int64{455}, got.GetSuspiciousContractStatusIds())

			roundTripFrom, roundTripThrough, err := handlers.ParseInclusiveCalendarDateRange(
				got.GetSuspiciousUpdatedFrom(), got.GetSuspiciousUpdatedThrough(),
			)
			require.NoError(t, err)
			if from == nil {
				assert.Nil(t, roundTripFrom)
			} else {
				require.NotNil(t, roundTripFrom)
				assert.True(t, from.Equal(*roundTripFrom))
			}
			if through == nil {
				assert.Nil(t, roundTripThrough)
			} else {
				require.NotNil(t, roundTripThrough)
				assert.True(t, through.Equal(*roundTripThrough))
			}
		})
	}
}

func TestUnloadToProtoDownloadAvailability(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.September, 1, 12, 0, 0, 0, time.UTC)
	future := now.Add(24 * time.Hour)
	past := now.Add(-time.Second)
	tests := []struct {
		name      string
		key       string
		expiresAt *time.Time
		available bool
	}{
		{name: "available before expiry", key: "exports/1.xlsx", expiresAt: &future, available: true},
		{name: "missing object key", expiresAt: &future},
		{name: "expired", key: "exports/1.xlsx", expiresAt: &past},
		{name: "expiry is exclusive", key: "exports/1.xlsx", expiresAt: &now},
		{name: "missing expiry", key: "exports/1.xlsx"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := unloadToProto(export.Unload{OutputKey: tt.key, OutputExpiresAt: tt.expiresAt}, now)
			assert.Equal(t, tt.available, got.GetDownloadAvailable())
			if tt.expiresAt == nil {
				assert.Nil(t, got.GetExpiresAt())
			} else {
				require.NotNil(t, got.GetExpiresAt())
				assert.True(t, got.GetExpiresAt().AsTime().Equal(*tt.expiresAt))
			}
		})
	}
}

func TestUnloadToProtoPreservesV1Fields(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.September, 1, 12, 0, 0, 0, time.UTC)
	unload := export.Unload{
		ID: 7, Status: export.UnloadStatusInProgress, Author: "alice",
		CreatedAt: now.Add(-time.Hour), UpdatedAt: now,
		Request:   export.GetIndicatorFilter{Page: 1, Limit: 2},
		Indicator: export.IndicatorProblematicContracts,
	}

	got := unloadToProto(unload, now)
	assert.Equal(t, int64(7), got.GetUnloadId())
	assert.Equal(t, "alice", got.GetAuthor())
	assert.Equal(t, pb.UnloadStatus_UNLOAD_STATUS_PROCESSING, got.GetStatus())
	assert.Equal(t, pb.Indicator_INDICATOR_ACCELERATED_PAYMENTS, got.GetIndicator())
	assert.True(t, got.GetCreatedAt().AsTime().Equal(unload.CreatedAt))
	assert.True(t, got.GetUpdatedAt().AsTime().Equal(unload.UpdatedAt))
	require.NotNil(t, got.GetRequest())
}

func TestSortCriteriaFromProtoRejectsEmptyField(t *testing.T) {
	t.Parallel()

	_, err := sortCriteriaFromProto(&shared.SortCriteria{})
	require.Error(t, err)
}
