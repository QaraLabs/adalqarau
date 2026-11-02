package contractsumincrease

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
)

// chainsStub answers chain reads by root contract; other reads are not used.
type chainsStub struct {
	indicator.ContractSumIncreaseRepository
	found map[int64]analysis.ContractDiff
	err   map[int64]error
}

func (s chainsStub) GetByRootID(_ context.Context, root int64) (*analysis.ContractDiff, error) {
	if err := s.err[root]; err != nil {
		return nil, err
	}
	if diff, ok := s.found[root]; ok {
		return &diff, nil
	}
	return nil, nil
}

func (chainsStub) ContractsByRootID(context.Context, int64) ([]contract.Contract, error) {
	return nil, nil
}

func (chainsStub) LastUpdatedAt(context.Context) (*time.Time, error) { return nil, nil }

type noCompanies struct{}

func (noCompanies) GetCompanyByBIN(context.Context, string) (*company.Company, error) {
	return nil, nil
}

func (noCompanies) GetCompaniesByBINs(context.Context, []string) (map[string]*company.Company, error) {
	return nil, nil
}

func rootContracts(t *testing.T, chains chainsStub, ids ...int64) (*connect.Response[pb.GetContractSumIncreasesByRootContractIdsResponse], error) {
	t.Helper()
	impl := NewContractDiffServiceServer(slog.New(slog.DiscardHandler), indicator.NewContractSumIncrease(chains, noCompanies{}, nil))
	return impl.GetContractSumIncreasesByRootContractIds(t.Context(),
		connect.NewRequest(&pb.GetContractSumIncreasesByRootContractIdsRequest{RootContractIds: ids}))
}

func reasonOf(t *testing.T, err error) apperror.Reason {
	t.Helper()
	appErr, ok := errors.AsType[*apperror.Error](err)
	require.True(t, ok, "%v", err)
	return appErr.Reason()
}

func TestRootContractsMissingRowIsNotFound(t *testing.T) {
	t.Parallel()

	_, err := rootContracts(t, chainsStub{}, 1)

	assert.Equal(t, apperror.ReasonRootContractsNotFound, reasonOf(t, err))
}

func TestRootContractsMissingRowIsSkippedAmongFoundOnes(t *testing.T) {
	t.Parallel()

	response, err := rootContracts(t, chainsStub{found: map[int64]analysis.ContractDiff{2: {ID: 2}}}, 1, 2)

	require.NoError(t, err)
	require.Len(t, response.Msg.GetContracts(), 1)
	assert.Equal(t, int64(2), response.Msg.GetContracts()[0].GetRootContractId())
}

func TestRootContractsBeforeTheFirstBuildSayNotBuilt(t *testing.T) {
	t.Parallel()

	_, err := rootContracts(t, chainsStub{err: map[int64]error{1: fmt.Errorf("read: %w", apperror.ErrAnalyticsNotBuilt)}}, 1)

	require.ErrorIs(t, err, apperror.ErrAnalyticsNotBuilt, "the interceptor turns this into analytics_not_built")
}

func TestRootContractsFailedReadIsNotReportedAsMissing(t *testing.T) {
	t.Parallel()

	_, err := rootContracts(t, chainsStub{
		found: map[int64]analysis.ContractDiff{2: {ID: 2}},
		err:   map[int64]error{1: errors.New("analytics is unavailable")},
	}, 2, 1)

	require.ErrorContains(t, err, "analytics is unavailable")
	assert.Equal(t, apperror.ReasonContractsFailed, reasonOf(t, err), "not partial, and not missing")
}
