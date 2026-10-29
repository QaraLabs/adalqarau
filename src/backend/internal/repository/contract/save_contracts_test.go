package contract

import (
	"context"
	"encoding/json"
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
			_, err := repository.Save(t.Context(), contracts, tt.batchSize)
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

	listRegionsCalls      int
	deletedActContractIDs []int64
	insertedActsJSON      string
	deletedPaymentIDs     []int64
	insertedPaymentsJSON  string
}

func (s *saveQueriesStub) ListRegions(context.Context) ([]db.Region, error) {
	s.listRegionsCalls++
	return nil, nil
}

func (s *saveQueriesStub) DeleteActsByContractIDs(_ context.Context, ids []int64) error {
	s.deletedActContractIDs = ids
	return nil
}

func (s *saveQueriesStub) InsertActsFromJSON(_ context.Context, payload string) error {
	s.insertedActsJSON = payload
	return nil
}

func (s *saveQueriesStub) DeleteContractPaymentsByContractIDs(_ context.Context, ids []int64) error {
	s.deletedPaymentIDs = ids
	return nil
}

func (s *saveQueriesStub) InsertContractPaymentsFromJSON(_ context.Context, payload string) error {
	s.insertedPaymentsJSON = payload
	return nil
}

func TestReconcileContractChildrenDeletesVanishedSnapshotsAndKeepsSourceIdentity(t *testing.T) {
	t.Parallel()

	queries := &saveQueriesStub{}
	contracts := []contractmodel.Contract{
		{ID: 10},
		{ID: 20, Deleted: 1, Acts: []contractmodel.Act{{ID: 9}}, ContractPayments: []contractmodel.Payment{{ID: 8, PayDate: "2026-01-01", PaySum: 1}}},
	}

	require.NoError(t, reconcileActsJSON(t.Context(), queries, contracts))
	require.NoError(t, reconcileContractPaymentsJSON(t.Context(), queries, contracts))
	assert.Equal(t, []int64{10, 20}, queries.deletedActContractIDs)
	assert.Equal(t, []int64{10, 20}, queries.deletedPaymentIDs)
	assert.JSONEq(t, `[]`, queries.insertedActsJSON)
	assert.JSONEq(t, `[]`, queries.insertedPaymentsJSON)

	active := []contractmodel.Contract{{
		ID:               30,
		Acts:             []contractmodel.Act{{ID: 7, TypeAct: 1, StatusID: 2, SumFine: 3}},
		ContractPayments: []contractmodel.Payment{{ID: 6, ActID: 7, PayDate: "2026-01-01", PaySum: 4, Currency: "KZT", Rate: 1}},
	}}
	require.NoError(t, reconcileActsJSON(t.Context(), queries, active))
	require.NoError(t, reconcileContractPaymentsJSON(t.Context(), queries, active))
	var acts []map[string]any
	var payments []map[string]any
	require.NoError(t, json.Unmarshal([]byte(queries.insertedActsJSON), &acts))
	require.NoError(t, json.Unmarshal([]byte(queries.insertedPaymentsJSON), &payments))
	assert.Equal(t, float64(7), acts[0]["id"])
	assert.Equal(t, float64(6), payments[0]["id"])
	assert.Equal(t, "KZT", payments[0]["currency"])
}

func TestReconcileContractChildrenNormalizesDatesAndSkipsMalformedPaymentDate(t *testing.T) {
	t.Parallel()

	queries := &saveQueriesStub{}
	contracts := []contractmodel.Contract{{
		ID: 30,
		Acts: []contractmodel.Act{{
			ID: 7, TypeAct: 1, AktDate: "not-a-date", ApproveDate: "2026-09-04T12:30:00+06:00",
		}},
		ContractPayments: []contractmodel.Payment{
			{ID: 6, PayDate: "not-a-date", PaySum: 4},
			{ID: 8, PayDate: "2026-09-04 12:30:00", CreateDate: "broken", PaySum: 5},
		},
	}}

	require.NoError(t, reconcileActsJSON(t.Context(), queries, contracts))
	require.NoError(t, reconcileContractPaymentsJSON(t.Context(), queries, contracts))
	var acts []map[string]any
	var payments []map[string]any
	require.NoError(t, json.Unmarshal([]byte(queries.insertedActsJSON), &acts))
	require.NoError(t, json.Unmarshal([]byte(queries.insertedPaymentsJSON), &payments))
	assert.Equal(t, "", acts[0]["akt_date"])
	assert.Equal(t, "2026-09-04T12:30:00+06:00", acts[0]["approve_date"])
	require.Len(t, payments, 1)
	assert.Equal(t, float64(8), payments[0]["id"])
	assert.Equal(t, "2026-09-04T12:30:00+05:00", payments[0]["pay_date"])
	assert.Equal(t, "", payments[0]["create_date"])
}

type saveTxSourceStub struct {
	beginCalls int
}

func (s *saveTxSourceStub) Begin(context.Context) (pgx.Tx, error) {
	s.beginCalls++
	return nil, errors.New("unexpected transaction")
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
	assert.Equal(t, []int64{1, 2, 3}, contractIDs(got))
	assert.Equal(t, []float64{200, 200, 300}, []float64{got[0].ContractSum, got[1].ContractSum, got[2].ContractSum})
	assert.Equal(t, before, contracts, "selection must not mutate caller snapshots")
}
