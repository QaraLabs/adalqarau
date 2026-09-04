package suspiciouscontracts

import (
	"context"
	"testing"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/require"
)

type executionDetailsService struct {
	service
	allowed []int64
}

func (s *executionDetailsService) GetExecutionDetails(
	_ context.Context,
	contractID int64,
	allowedRegionIDs []int64,
) (model.ExecutionDetails, error) {
	s.allowed = allowedRegionIDs
	return model.ExecutionDetails{
		ContractID: contractID,
		StatusName: "Исполнен",
		Events:     []model.ExecutionEvent{{Type: "payment", SourceID: 3, Amount: 125}},
	}, nil
}

func TestGetContractExecutionDetailsUsesAuthenticatedRegionScope(t *testing.T) {
	svc := &executionDetailsService{}
	impl := NewSuspiciousContractsServiceServer(svc)
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID: 1, Username: "viewer", Regions: region.Regions{region.Astana},
	})

	response, err := impl.GetContractExecutionDetails(ctx, connect.NewRequest(
		&pb.GetContractExecutionDetailsRequest{ContractId: 42},
	))
	require.NoError(t, err)
	require.Equal(t, []int64{int64(region.Astana)}, svc.allowed)
	require.Equal(t, int64(42), response.Msg.GetDetails().GetContractId())
	require.Equal(t, "payment", response.Msg.GetDetails().GetEvents()[0].GetType())
}
