package syncing

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// resolvingRepositoryStub returns contracts the way the real repository does:
// with a region resolved, which the input does not carry.
type resolvingRepositoryStub struct {
	IngestionRepository
	resolveErr error
	marks      int
}

func (r *resolvingRepositoryStub) Resolve(
	_ context.Context,
	contracts []contractmodel.Contract,
) ([]contractmodel.Contract, error) {
	if r.resolveErr != nil {
		return nil, r.resolveErr
	}
	resolved := make([]contractmodel.Contract, len(contracts))
	for i, c := range contracts {
		c.RegionID = 7
		resolved[i] = c
	}
	return resolved, nil
}

func (r *resolvingRepositoryStub) MarkIngestion(context.Context) error {
	r.marks++
	return nil
}

type factStoreStub struct {
	err          error
	contracts    []contractmodel.Contract
	tenders      []int64
	participants [][]contractmodel.TenderParticipant
}

func (m *factStoreStub) IngestContracts(_ context.Context, contracts []contractmodel.Contract) error {
	if m.err != nil {
		return m.err
	}
	m.contracts = append(m.contracts, contracts...)
	return nil
}

func (m *factStoreStub) IngestTenderParticipants(
	_ context.Context,
	trdBuyID int64,
	participants []contractmodel.TenderParticipant,
) error {
	if m.err != nil {
		return m.err
	}
	m.tenders = append(m.tenders, trdBuyID)
	m.participants = append(m.participants, participants)
	return nil
}

func TestSaveContractsStoresWhatWasResolved(t *testing.T) {
	t.Parallel()

	repository := &resolvingRepositoryStub{}
	facts := &factStoreStub{}
	service := NewIngestionService(slog.New(slog.DiscardHandler), repository, businessConfigRepositoryStub{}, procurementClientStub{}, facts)

	err := service.SaveContracts(t.Context(), []contractmodel.Contract{
		{ID: 1},
		// National companies are not stored.
		{ID: 2, Supplier: company.Company{MarkNationalCompany: 1}},
	})
	require.NoError(t, err)

	require.Len(t, facts.contracts, 1)
	assert.Equal(t, int64(1), facts.contracts[0].ID)
	assert.Equal(t, int32(7), facts.contracts[0].RegionID, "the store receives the resolved contract, not the input")
	assert.Equal(t, 2, repository.marks, "the write is bracketed by two marks")
}

func TestSaveContractsFailsWhenTheStoreFails(t *testing.T) {
	t.Parallel()

	storeErr := errors.New("analytics unavailable")
	repository := &resolvingRepositoryStub{}
	service := NewIngestionService(slog.New(slog.DiscardHandler), repository, businessConfigRepositoryStub{}, procurementClientStub{}, &factStoreStub{err: storeErr})

	err := service.SaveContracts(t.Context(), []contractmodel.Contract{{ID: 1}})
	require.ErrorIs(t, err, storeErr)
	assert.Equal(t, 1, repository.marks, "the mark before the write stands")
}

func TestSaveContractsDoesNotStoreWhatCouldNotBeResolved(t *testing.T) {
	t.Parallel()

	resolveErr := errors.New("regions unavailable")
	facts := &factStoreStub{}
	service := NewIngestionService(
		slog.New(slog.DiscardHandler),
		&resolvingRepositoryStub{resolveErr: resolveErr}, businessConfigRepositoryStub{}, procurementClientStub{}, facts,
	)

	err := service.SaveContracts(t.Context(), []contractmodel.Contract{{ID: 1}})
	require.ErrorIs(t, err, resolveErr)
	assert.Empty(t, facts.contracts)
}

func TestTenderParticipantsAreStoredIncludingEmptyLists(t *testing.T) {
	t.Parallel()

	repository := &resolvingRepositoryStub{}
	facts := &factStoreStub{}
	client := procurementClientStub{fetchTenderParticipants: func(
		_ context.Context, trdBuyID int64, _ int,
	) ([]contractmodel.TenderParticipant, error) {
		if trdBuyID == 42 {
			return nil, nil
		}
		return []contractmodel.TenderParticipant{{ID: 1, SupplierBIN: " 200 "}}, nil
	}}
	service := NewIngestionService(slog.New(slog.DiscardHandler), repository, businessConfigRepositoryStub{}, client, facts)

	require.NoError(t, service.FetchAndSaveTenderParticipantsByTrdBuyID(t.Context(), 41))
	require.NoError(t, service.FetchAndSaveTenderParticipantsByTrdBuyID(t.Context(), 42))

	assert.Equal(t, []int64{41, 42}, facts.tenders)
	assert.Equal(t, "200", facts.participants[0][0].SupplierBIN, "the store receives enriched participants")
	assert.Empty(t, facts.participants[1])
	assert.Equal(t, 4, repository.marks)
}

func TestTenderParticipantsFailWhenTheStoreFails(t *testing.T) {
	t.Parallel()

	storeErr := errors.New("analytics unavailable")
	client := procurementClientStub{fetchTenderParticipants: func(
		context.Context, int64, int,
	) ([]contractmodel.TenderParticipant, error) {
		return nil, nil
	}}
	service := NewIngestionService(
		slog.New(slog.DiscardHandler),
		&resolvingRepositoryStub{}, businessConfigRepositoryStub{}, client, &factStoreStub{err: storeErr},
	)

	err := service.FetchAndSaveTenderParticipantsByTrdBuyID(t.Context(), 42)
	require.ErrorIs(t, err, storeErr)
}
