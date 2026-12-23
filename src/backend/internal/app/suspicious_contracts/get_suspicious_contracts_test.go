package suspiciouscontracts

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	"github.com/stretchr/testify/require"
)

type listContractsService struct {
	service
	items []model.Contract
}

func (s *listContractsService) ListContracts(
	context.Context, model.ListFilter,
) ([]model.Contract, int64, *time.Time, bool, error) {
	return s.items, int64(len(s.items)), &time.Time{}, false, nil
}

func TestGetSuspiciousContractsReportsTheVersionOfTheScores(t *testing.T) {
	ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{UserID: 1, Username: "viewer"})
	version := func(items ...model.Contract) int32 {
		impl := NewSuspiciousContractsServiceServer(&listContractsService{items: items})
		response, err := impl.GetSuspiciousContracts(ctx, connect.NewRequest(&pb.GetSuspiciousContractsRequest{}))
		require.NoError(t, err)
		return response.Msg.GetMeta().GetScoringVersion()
	}

	require.Equal(t, int32(3), version(model.Contract{ContractID: 1, AlgorithmVersion: 3}))
	require.Zero(t, version(), "no score is served, so none has a version")
}
