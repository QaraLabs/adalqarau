package syncing

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type resolveQueriesStub struct {
	IngestionQueries
	err error
}

func (s resolveQueriesStub) ListRegions(context.Context) ([]db.Region, error) {
	return []db.Region{{RegionID: 7, Values: []string{"Тестоград"}}}, s.err
}

func TestResolveFillsRegionAndBinsOfTheNewestSnapshot(t *testing.T) {
	t.Parallel()

	repository := NewIngestionStore(resolveQueriesStub{})
	resolved, err := repository.Resolve(t.Context(), []contractmodel.Contract{
		{ID: 1, LastUpdateDate: "2025-01-01 10:00:00", CustomerLegalAddress: "Тестоград", CustomerBIN: "old"},
		{ID: 1, LastUpdateDate: "2025-01-02 10:00:00", CustomerLegalAddress: "Тестоград", CustomerBIN: " new "},
	})

	require.NoError(t, err)
	require.Len(t, resolved, 1)
	assert.Equal(t, int32(7), resolved[0].RegionID)
	assert.Equal(t, "new", resolved[0].Customer.BIN)
}

func TestResolveFailsWithoutRegions(t *testing.T) {
	t.Parallel()

	repository := NewIngestionStore(resolveQueriesStub{err: errors.New("database is down")})
	_, err := repository.Resolve(t.Context(), []contractmodel.Contract{{ID: 1}})

	require.ErrorContains(t, err, "list regions")
}

func TestNewestContractSnapshots(t *testing.T) {
	t.Parallel()
	contracts := []contractmodel.Contract{
		{ID: 3, LastUpdateDate: "2026-09-05T05:00:00Z", ContractSum: 300},
		{ID: 2, LastUpdateDate: "invalid", ContractSum: 100},
		{ID: 1, LastUpdateDate: "2026-09-05 10:00:00", ContractSum: 100},
		{ID: 3, LastUpdateDate: "2026-09-04T05:00:00Z", ContractSum: 50},
		{ID: 1, LastUpdateDate: "2026-09-05T05:00:00Z", ContractSum: 200},
		{ID: 2, ContractSum: 200},
		{ID: 3, ContractSum: 100},
	}
	before := append([]contractmodel.Contract(nil), contracts...)
	got := newestContractSnapshots(contracts)
	require.Len(t, got, 3)
	assert.Equal(t, []int64{1, 2, 3}, []int64{got[0].ID, got[1].ID, got[2].ID})
	assert.Equal(t, []float64{200, 200, 300}, []float64{got[0].ContractSum, got[1].ContractSum, got[2].ContractSum})
	assert.Equal(t, before, contracts, "selection must not mutate caller snapshots")
}
