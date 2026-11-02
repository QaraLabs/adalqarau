package analytics

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

// TestAgainstLiveAnalytics drives a running analytics service through the adapter: ingest,
// build, publish, read. It runs only when ANALYTICS_LIVE_URL and
// ANALYTICS_LIVE_TOKEN point at a disposable instance, because it publishes a
// build there.
func TestAgainstLiveAnalytics(t *testing.T) {
	baseURL, token := os.Getenv("ANALYTICS_LIVE_URL"), os.Getenv("ANALYTICS_LIVE_TOKEN")
	if baseURL == "" || token == "" {
		t.Skip("set ANALYTICS_LIVE_URL and ANALYTICS_LIVE_TOKEN to run against a disposable analytics service")
	}
	client, err := NewClient(baseURL, token)
	require.NoError(t, err)
	ctx := t.Context()

	// Identifiers are unique per run so reruns against the same instance
	// do not see each other's contracts.
	base := time.Now().UnixNano() % 1_000_000_000_000
	dumped, fair := base+1, base+2
	contracts := []contract.Contract{
		{
			ID: dumped, RootID: dumped, FinYear: 2025, RegionID: 4, ContractSum: 1_000_000,
			CustomerBIN: "100000000001", SupplierBIN: "200000000001",
			LastUpdateDate: "2026-09-05 10:00:00", CrDate: "2025-06-30 23:30:00",
			FaktTradeName: "Аукцион", TrdBuyID: base,
			Customer:      company.Company{PID: base, BIN: "100000000001", NameRu: "Акимат"},
			ContractUnits: []contract.Unit{{Plans: &contract.Plan{ID: dumped, Amount: 4_000_000, IsActive: 1}}},
		},
		{
			ID: fair, RootID: fair, FinYear: 2025, RegionID: 4, ContractSum: 1_000_000,
			CustomerBIN: "100000000001", SupplierBIN: "200000000001",
			LastUpdateDate: "2026-09-05 10:00:00",
			ContractUnits:  []contract.Unit{{Plans: &contract.Plan{ID: fair, Amount: 1_050_000, IsActive: 1}}},
		},
	}
	require.NoError(t, client.IngestContracts(ctx, contracts))
	require.NoError(t, client.IngestTenderParticipants(ctx, base, []contract.TenderParticipant{
		{ID: base, SupplierBIN: "200000000001", DateApply: "2025-06-01 09:00:00"},
	}))

	buildID := fmt.Sprintf("live%d", base)
	params := StepParams{"super_dumping": {"sum_threshold": 500_000, "percentage_threshold": 20}}
	require.NoError(t, client.RunBuild(ctx, buildID, params))
	require.NoError(t, client.RunBuild(ctx, buildID, params), "running a published build again changes nothing")

	reads := client.SuperDumpingReads()
	filter := export.GetIndicatorFilter{
		Limit:      10,
		Regions:    region.Regions{region.FromInt32(4)},
		SearchText: export.SortOption{ID: fmt.Sprint(dumped)},
	}
	found, err := reads.List(ctx, filter)
	require.NoError(t, err)
	require.Len(t, found, 1)
	assert.Equal(t, dumped, found[0].ID)
	assert.InDelta(t, 75, found[0].DumpingPercentage, 1e-9)
	assert.InDelta(t, 4_000_000, found[0].TotalPlannedSum, 0)
	require.NotNil(t, found[0].LastContractDate)
	assert.Equal(t, "2025-06-30", *found[0].LastContractDate)

	count, err := reads.Count(ctx, filter)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	// The same contract is invisible to a user restricted to another region.
	filter.Regions = region.Regions{region.FromInt32(5)}
	found, err = reads.List(ctx, filter)
	require.NoError(t, err)
	assert.Empty(t, found)

	filter.Regions = nil
	filter.SearchText = export.SortOption{ID: fmt.Sprint(fair)}
	found, err = reads.List(ctx, filter)
	require.NoError(t, err)
	assert.Empty(t, found, "a contract 4.8% below plan is not super dumping")

	batch, err := reads.ListExportBatch(ctx, export.GetIndicatorFilter{}, dumped-1, 1)
	require.NoError(t, err)
	require.Len(t, batch, 1)
	assert.Equal(t, dumped, batch[0].ID)

	years, err := reads.AvailableYears(ctx)
	require.NoError(t, err)
	assert.Contains(t, years, int32(2025))

	lastUpdatedAt, err := reads.LastUpdatedAt(ctx)
	require.NoError(t, err)
	require.NotNil(t, lastUpdatedAt)
	assert.WithinDuration(t, time.Now(), *lastUpdatedAt, time.Minute)
}
