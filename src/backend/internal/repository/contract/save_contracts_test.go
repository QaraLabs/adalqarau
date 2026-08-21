package contract

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveRejectsInvalidBatchSizeBeforeSideEffects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		batchSize int
	}{
		{name: "zero", batchSize: 0},
		{name: "negative", batchSize: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			queries := &saveQueriesStub{}
			txSource := &saveTxSourceStub{}
			queriesForTxCalls := 0
			repository := NewRepository(queries, txSource, func(pgx.Tx) Queries {
				queriesForTxCalls++
				return queries
			})
			contracts := []contractmodel.Contract{{CustomerBIN: "customer-bin"}}
			wantContracts := append([]contractmodel.Contract(nil), contracts...)
			err := repository.Save(t.Context(), contracts, tt.batchSize)
			require.ErrorIs(t, err, errInvalidBatchSize)
			assert.ErrorContains(t, err, "save contracts: batch size must be positive")
			assert.Equal(t, wantContracts, contracts)
			assert.Zero(t, queries.listRegionsCalls)
			assert.Zero(t, txSource.beginCalls)
			assert.Zero(t, queriesForTxCalls)
		})
	}
}

type saveQueriesStub struct {
	Queries

	listRegionsCalls int
}

func (s *saveQueriesStub) ListRegions(context.Context) ([]db.Region, error) {
	s.listRegionsCalls++
	return nil, nil
}

type saveTxSourceStub struct {
	beginCalls int
}

func (s *saveTxSourceStub) Begin(context.Context) (pgx.Tx, error) {
	s.beginCalls++
	return nil, errors.New("unexpected transaction")
}
