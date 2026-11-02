package suspiciouscontracts

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetSuspiciousContractScoreHistory(
	ctx context.Context,
	req *connect.Request[pb.GetSuspiciousContractScoreHistoryRequest],
) (*connect.Response[pb.GetSuspiciousContractScoreHistoryResponse], error) {
	const op = "suspicious_contracts.Implementation.GetSuspiciousContractScoreHistory"

	if req.Msg.GetContractId() <= 0 {
		return nil, apperror.BadRequest(nil, apperror.ReasonInvalidContractID)
	}

	fromDate, toDate, err := handlers.ParseInclusiveCalendarDateRange(
		req.Msg.GetFromDate(),
		req.Msg.GetToDate(),
	)
	if err != nil {
		return nil, apperror.BadRequest(err, apperror.ReasonInvalidDateRange)
	}

	ctxInfo, ctxErr := context_info.GetContextInfo(ctx)
	if ctxErr != nil {
		return nil, apperror.Wrap(
			op,
			ctxErr,
			apperror.ReasonUserInformationFailed,
			apperror.Internal,
		)
	}

	allowedRegionIDs, _ := ctxInfo.Regions.AccessFilterInt64s()

	items, err := impl.svc.GetScoreHistory(
		ctx,
		req.Msg.GetContractId(),
		fromDate,
		toDate,
		int(req.Msg.GetLimit()),
		allowedRegionIDs,
	)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonSuspiciousScoreHistoryFailed,
			apperror.Internal,
		)
	}

	respItems := make([]*pb.SuspiciousContractScoreHistoryItem, 0, len(items))
	for _, item := range items {
		respItems = append(respItems, &pb.SuspiciousContractScoreHistoryItem{
			Score:            int32(item.Score),
			RiskLevel:        item.RiskLevel,
			CalculatedAt:     timestamppb.New(item.CalculatedAt),
			AlgorithmVersion: int32(item.AlgorithmVersion),
		})
	}

	return connect.NewResponse(&pb.GetSuspiciousContractScoreHistoryResponse{Items: respItems}), nil
}
