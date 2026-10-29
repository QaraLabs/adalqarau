package contract

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// storingRepositoryStub returns contracts the way the real repository does:
// with a region resolved, which the input does not carry.
type storingRepositoryStub struct {
	Repository
	saveErr              error
	participantsErr      error
	savedParticipantsFor []int64
}

func (r *storingRepositoryStub) Save(
	_ context.Context,
	contracts []contractmodel.Contract,
	_ int,
) ([]contractmodel.Contract, error) {
	if r.saveErr != nil {
		return nil, r.saveErr
	}
	stored := make([]contractmodel.Contract, len(contracts))
	for i, c := range contracts {
		c.RegionID = 7
		stored[i] = c
	}
	return stored, nil
}

func (r *storingRepositoryStub) SaveTenderParticipants(
	_ context.Context,
	trdBuyID int64,
	_ []contractmodel.TenderParticipant,
) error {
	if r.participantsErr != nil {
		return r.participantsErr
	}
	r.savedParticipantsFor = append(r.savedParticipantsFor, trdBuyID)
	return nil
}

type factMirrorStub struct {
	err          error
	contracts    []contractmodel.Contract
	tenders      []int64
	participants [][]contractmodel.TenderParticipant
}

func (m *factMirrorStub) IngestContracts(_ context.Context, contracts []contractmodel.Contract) error {
	if m.err != nil {
		return m.err
	}
	m.contracts = append(m.contracts, contracts...)
	return nil
}

func (m *factMirrorStub) IngestTenderParticipants(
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

func TestSaveContractsMirrorsWhatWasStored(t *testing.T) {
	t.Parallel()

	mirror := &factMirrorStub{}
	service := NewMirroringIngestionService(
		&storingRepositoryStub{}, businessConfigRepositoryStub{}, procurementClientStub{}, mirror,
	)

	err := service.SaveContracts(t.Context(), []contractmodel.Contract{
		{ID: 1},
		// National companies are not stored, so they are not mirrored either.
		{ID: 2, Supplier: company.Company{MarkNationalCompany: 1}},
	})
	require.NoError(t, err)

	require.Len(t, mirror.contracts, 1)
	assert.Equal(t, int64(1), mirror.contracts[0].ID)
	assert.Equal(t, int32(7), mirror.contracts[0].RegionID, "the mirror receives the stored contract, not the input")
}

func TestSaveContractsFailsWhenTheMirrorFails(t *testing.T) {
	t.Parallel()

	mirrorErr := errors.New("argus unavailable")
	service := NewMirroringIngestionService(
		&storingRepositoryStub{}, businessConfigRepositoryStub{}, procurementClientStub{}, &factMirrorStub{err: mirrorErr},
	)

	err := service.SaveContracts(t.Context(), []contractmodel.Contract{{ID: 1}})
	require.ErrorIs(t, err, mirrorErr)
}

func TestSaveContractsDoesNotMirrorAFailedSave(t *testing.T) {
	t.Parallel()

	saveErr := errors.New("database unavailable")
	mirror := &factMirrorStub{}
	service := NewMirroringIngestionService(
		&storingRepositoryStub{saveErr: saveErr}, businessConfigRepositoryStub{}, procurementClientStub{}, mirror,
	)

	err := service.SaveContracts(t.Context(), []contractmodel.Contract{{ID: 1}})
	require.ErrorIs(t, err, saveErr)
	assert.Empty(t, mirror.contracts)
}

func TestSaveContractsWithoutMirror(t *testing.T) {
	t.Parallel()

	service := NewIngestionService(&storingRepositoryStub{}, businessConfigRepositoryStub{}, procurementClientStub{})
	require.NoError(t, service.SaveContracts(t.Context(), []contractmodel.Contract{{ID: 1}}))
}

func TestTenderParticipantsAreMirroredIncludingEmptyLists(t *testing.T) {
	t.Parallel()

	repository := &storingRepositoryStub{}
	mirror := &factMirrorStub{}
	client := procurementClientStub{fetchTenderParticipants: func(
		_ context.Context, trdBuyID int64, _ int,
	) ([]contractmodel.TenderParticipant, error) {
		if trdBuyID == 42 {
			return nil, nil
		}
		return []contractmodel.TenderParticipant{{ID: 1, SupplierBIN: " 200 "}}, nil
	}}
	service := NewMirroringIngestionService(repository, businessConfigRepositoryStub{}, client, mirror)

	require.NoError(t, service.FetchAndSaveTenderParticipantsByTrdBuyID(t.Context(), 41))
	require.NoError(t, service.FetchAndSaveTenderParticipantsByTrdBuyID(t.Context(), 42))

	assert.Equal(t, []int64{41, 42}, repository.savedParticipantsFor)
	assert.Equal(t, []int64{41, 42}, mirror.tenders)
	assert.Equal(t, "200", mirror.participants[0][0].SupplierBIN, "the mirror receives enriched participants")
	assert.Empty(t, mirror.participants[1])
}

func TestTenderParticipantsFailWhenTheMirrorFails(t *testing.T) {
	t.Parallel()

	mirrorErr := errors.New("argus unavailable")
	client := procurementClientStub{fetchTenderParticipants: func(
		context.Context, int64, int,
	) ([]contractmodel.TenderParticipant, error) {
		return nil, nil
	}}
	service := NewMirroringIngestionService(
		&storingRepositoryStub{}, businessConfigRepositoryStub{}, client, &factMirrorStub{err: mirrorErr},
	)

	err := service.FetchAndSaveTenderParticipantsByTrdBuyID(t.Context(), 42)
	require.ErrorIs(t, err, mirrorErr)
}
